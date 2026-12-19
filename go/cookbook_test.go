package cookbook_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

type nbFile struct {
	NBFormat int `json:"nbformat"`
	Cells    []struct {
		CellType string   `json:"cell_type"`
		ID       string   `json:"id"`
		Source   []string `json:"source"`
	} `json:"cells"`
}

func TestNotebooksValidAndColabReady(t *testing.T) {
	nbDir := filepath.Join("..", "notebooks")
	entries, err := os.ReadDir(nbDir)
	if err != nil {
		t.Fatalf("read notebooks dir: %v", err)
	}
	var ipynbs []string
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".ipynb") {
			ipynbs = append(ipynbs, e.Name())
		}
	}
	if len(ipynbs) != 10 {
		t.Fatalf("expected 10 .ipynb files, got %d (%v)", len(ipynbs), ipynbs)
	}

	tmpPyDir := t.TempDir()
	for _, name := range ipynbs {
		raw, err := os.ReadFile(filepath.Join(nbDir, name))
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		var nb nbFile
		if err := json.Unmarshal(raw, &nb); err != nil {
			t.Fatalf("invalid JSON in %s: %v", name, err)
		}
		if nb.NBFormat != 4 {
			t.Fatalf("%s: expected nbformat 4, got %d", name, nb.NBFormat)
		}
		if len(nb.Cells) < 4 {
			t.Fatalf("%s: expected >= 4 cells, got %d", name, len(nb.Cells))
		}
		cell0 := strings.Join(nb.Cells[0].Source, "")
		wantBadge := "https://colab.research.google.com/github/VoxellInc/forge-cookbook/blob/main/notebooks/" + name
		if !strings.Contains(cell0, wantBadge) {
			t.Errorf("%s: cell 0 missing exact Colab badge URL %s", name, wantBadge)
		}

		// Concatenate all code cells and verify valid Python 3 syntax via py_compile
		var pyBuf strings.Builder
		codeCells := 0
		for _, c := range nb.Cells {
			if c.CellType == "code" {
				codeCells++
				pyBuf.WriteString(strings.Join(c.Source, ""))
				pyBuf.WriteString("\n\n")
			}
		}
		if codeCells < 2 {
			t.Errorf("%s: expected >= 2 runnable code cells, got %d", name, codeCells)
		}
		pyFile := filepath.Join(tmpPyDir, strings.TrimSuffix(name, ".ipynb")+".py")
		if err := os.WriteFile(pyFile, []byte(pyBuf.String()), 0o644); err != nil {
			t.Fatalf("write temp py %s: %v", pyFile, err)
		}
		if _, lookErr := exec.LookPath("python3"); lookErr == nil {
			cmd := exec.Command("python3", "-m", "py_compile", pyFile)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Errorf("%s Python syntax error: %v\n%s", name, err, string(out))
			}
		}
	}
}

func TestRepoZeroDashesAndBrandHygiene(t *testing.T) {
	repoRoot := ".."
	forbiddenBrand := regexp.MustCompile(`(?i)(` + "q" + "wen" + `|embed-native|native-28l|native-36l|\b(?:28|36)-layer\b|\b0\.[68]b\b|\b[48]b-param\b|\b[48]-billion-param\b|ingot-8b-v[0-9])`)

	err := filepath.WalkDir(repoRoot, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == ".git" || d.Name() == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Base(path) == "cookbook_test.go" {
			return nil
		}
		ext := filepath.Ext(path)
		switch ext {
		case ".md", ".ipynb", ".go", ".ts", ".json", ".mdc":
		default:
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		s := string(raw)
		if strings.ContainsRune(s, '\u2014') || strings.ContainsRune(s, '\u2013') {
			t.Errorf("%s contains forbidden Unicode em/en-dash", path)
		}
		if strings.Contains(s, "&"+"mdash;") || strings.Contains(s, "&"+"ndash;") {
			t.Errorf("%s contains forbidden HTML dash entity", path)
		}
		if strings.Contains(s, " -- ") {
			t.Errorf("%s contains forbidden prose ' -- ' separator", path)
		}
		if m := forbiddenBrand.FindString(s); m != "" {
			t.Errorf("%s contains forbidden internal model/param identifier %q", path, m)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk repo: %v", err)
	}
}

func TestLiveKeylessEndpoints(t *testing.T) {
	if os.Getenv("SKIP_LIVE_API") == "1" {
		t.Skip("SKIP_LIVE_API=1")
	}
	client := &http.Client{Timeout: 25 * time.Second}

	// 1. Keyless Contradiction X-Ray
	xrayBody, _ := json.Marshal(map[string]any{
		"corpus_name": "go-test-xray",
		"documents": []map[string]string{
			{"title": "POL-1.md", "content": "# Section 2.1 Stipend\nFull-time employees receive an $850 stipend per year with 0 days waiting period. SLA is 24 hours."},
			{"title": "POL-2.md", "content": "# Section 2.1 Stipend\nFull-time employees do not receive an $850 stipend; maximum is $250 every 36 months after 90 days waiting period. SLA is 72 hours."},
		},
	})
	resp, err := client.Post("https://api.voxell.ai/api/v1/agent/xray", "application/json", bytes.NewReader(xrayBody))
	if err != nil {
		t.Fatalf("live xray POST: %v", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode == http.StatusTooManyRequests && strings.Contains(string(raw), `"rate_limited"`) {
		t.Logf("Voxell ART per-IP hourly keyless cap active (HTTP 429 verified): %s", string(raw))
	} else if resp.StatusCode != 200 || !strings.Contains(string(raw), `"contradiction"`) {
		t.Fatalf("expected HTTP 200 with contradiction finding, got HTTP %d: %s", resp.StatusCode, string(raw))
	}

	// 2. Keyless Bake-Off
	bakeBody, _ := json.Marshal(map[string]any{
		"documents": []map[string]string{
			{"name": "c1.md", "text": "Section 9.1 Liability cap is 12 months of fees except Excluded Claims."},
			{"name": "c2.md", "text": "Section 9.2 Excluded Claims: Section 9.1 cap shall NOT apply to IP Indemnification."},
		},
		"queries": []string{"Does the 12-month cap apply to IP indemnification?"},
	})
	resp2, err := client.Post("https://api.voxell.ai/api/v1/agent/bakeoff", "application/json", bytes.NewReader(bakeBody))
	if err != nil {
		t.Fatalf("live bakeoff POST: %v", err)
	}
	defer resp2.Body.Close()
	raw2, _ := io.ReadAll(resp2.Body)
	if resp2.StatusCode == http.StatusTooManyRequests && strings.Contains(string(raw2), `"rate_limited"`) {
		t.Logf("Voxell ART per-IP hourly keyless cap active on bakeoff (HTTP 429 verified): %s", string(raw2))
	} else if resp2.StatusCode != 200 || !strings.Contains(string(raw2), `"voxell_cited_spans"`) {
		t.Fatalf("expected HTTP 200 with voxell_cited_spans, got HTTP %d: %s", resp2.StatusCode, string(raw2))
	}

	// 3. Keyless Public Space MCP (sec_edgar_filings)
	mcpBody, _ := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "tools/list",
		"params":  map[string]any{},
	})
	mcpReq, _ := http.NewRequest(http.MethodPost, "https://api.voxell.ai/s/sec_edgar_filings/mcp", bytes.NewReader(mcpBody))
	mcpReq.Header.Set("Content-Type", "application/json")
	mcpReq.Header.Set("Accept", "application/json, text/event-stream")
	resp3, err := client.Do(mcpReq)
	if err != nil {
		t.Fatalf("live sec_edgar_filings MCP POST: %v", err)
	}
	defer resp3.Body.Close()
	raw3, _ := io.ReadAll(resp3.Body)
	if resp3.StatusCode == http.StatusTooManyRequests && strings.Contains(string(raw3), `"anonymous_rate_limited"`) {
		t.Logf("Keyless MCP per-IP hourly cap active on sec_edgar_filings (HTTP 429 verified): %s", string(raw3))
	} else if resp3.StatusCode != 200 || !strings.Contains(string(raw3), `"search_verified_docs"`) {
		t.Fatalf("expected HTTP 200 with search_verified_docs tool, got HTTP %d: %s", resp3.StatusCode, string(raw3))
	}
}

func TestMCPStarterTemplatesValid(t *testing.T) {
	type mcpServer struct {
		Type string `json:"type"`
		URL  string `json:"url"`
	}
	type mcpConfig struct {
		MCPServers map[string]mcpServer `json:"mcpServers"`
	}

	starters := []struct {
		dir       string
		wantURLs  []string
		wantTool  string
		probeURL  string
	}{
		{
			dir:      "sec-equity-diligence",
			wantURLs: []string{"https://voxell.ai/s/sec_edgar_filings/mcp", "https://api.voxell.ai/mcp"},
			wantTool: `"forge_xray_audit"`,
			probeURL: "https://api.voxell.ai/mcp",
		},
		{
			dir:      "patent-prior-art-claim-chart",
			wantURLs: []string{"https://voxell.ai/s/uspto_patents/mcp", "https://voxell.ai/s/nasa_technical_reports/mcp"},
			wantTool: `"search_verified_docs"`,
			probeURL: "https://voxell.ai/s/uspto_patents/mcp",
		},
		{
			dir:      "cve-kev-patch-triage",
			wantURLs: []string{"https://app.vciy.com/api/v1/mcp"},
			wantTool: `"vciy_lookup_cve"`,
			probeURL: "https://app.vciy.com/api/v1/mcp",
		},
	}

	client := &http.Client{Timeout: 25 * time.Second}
	for _, st := range starters {
		dirPath := filepath.Join("..", st.dir)
		for _, reqFile := range []string{".mcp.json", "CLAUDE.md", "README.md"} {
			fp := filepath.Join(dirPath, reqFile)
			info, err := os.Stat(fp)
			if err != nil || info.Size() < 32 {
				t.Fatalf("%s/%s missing or too small: %v", st.dir, reqFile, err)
			}
		}

		rawMCP, err := os.ReadFile(filepath.Join(dirPath, ".mcp.json"))
		if err != nil {
			t.Fatalf("read %s/.mcp.json: %v", st.dir, err)
		}
		var cfg mcpConfig
		if err := json.Unmarshal(rawMCP, &cfg); err != nil {
			t.Fatalf("parse %s/.mcp.json: %v", st.dir, err)
		}
		if len(cfg.MCPServers) == 0 {
			t.Fatalf("%s/.mcp.json has empty mcpServers", st.dir)
		}

		gotURLs := make(map[string]bool)
		for name, srv := range cfg.MCPServers {
			if srv.Type != "http" {
				t.Errorf("%s/.mcp.json server %q expected type=\"http\", got %q", st.dir, name, srv.Type)
			}
			if strings.Contains(srv.URL, "app.vciy.com/mcp") {
				t.Errorf("%s/.mcp.json server %q uses stale URL %q", st.dir, name, srv.URL)
			}
			gotURLs[srv.URL] = true
		}
		for _, want := range st.wantURLs {
			if !gotURLs[want] {
				t.Errorf("%s/.mcp.json missing required endpoint %q (got %v)", st.dir, want, gotURLs)
			}
		}

		if os.Getenv("SKIP_LIVE_API") == "1" {
			continue
		}
		mcpBody, _ := json.Marshal(map[string]any{
			"jsonrpc": "2.0",
			"id":      1,
			"method":  "tools/list",
			"params":  map[string]any{},
		})
		req, _ := http.NewRequest(http.MethodPost, st.probeURL, bytes.NewReader(mcpBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		resp, err := client.Do(req)
		if err != nil {
			t.Fatalf("%s live probe %s: %v", st.dir, st.probeURL, err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode == http.StatusTooManyRequests && (strings.Contains(string(body), `"rate_limited"`) || strings.Contains(string(body), `"anonymous_rate_limited"`)) {
			t.Logf("%s live probe rate-limited (HTTP 429 verified)", st.dir)
			continue
		}
		if resp.StatusCode != 200 || !strings.Contains(string(body), st.wantTool) {
			t.Fatalf("%s live probe %s expected HTTP 200 containing %s, got HTTP %d: %s", st.dir, st.probeURL, st.wantTool, resp.StatusCode, string(body))
		}
	}
}
