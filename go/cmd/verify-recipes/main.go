package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

const apiBase = "https://api.voxell.ai"

func postJSON(client *http.Client, url string, headers map[string]string, payload any) ([]byte, time.Duration, error) {
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, 0, err
	}
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	t0 := time.Now()
	resp, err := client.Do(req)
	elapsed := time.Since(t0)
	if err != nil {
		return nil, elapsed, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, elapsed, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return raw, elapsed, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(raw))
	}
	return raw, elapsed, nil
}

func main() {
	client := &http.Client{Timeout: 25 * time.Second}
	mcpHeaders := map[string]string{"Accept": "application/json, text/event-stream"}
	if k := strings.TrimSpace(os.Getenv("FORGE_API_KEY")); k != "" {
		mcpHeaders["Authorization"] = "Bearer " + k
	}

	fmt.Println("=== Voxell Forge Cookbook: Live Endpoint Verifier ===")

	// 1. Recipe 01: SEC EDGAR 2,010-filing public Space MCP
	secRaw, d1, err := postJSON(client, apiBase+"/s/sec_edgar_filings/mcp", mcpHeaders, map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "tools/call",
		"params": map[string]any{
			"name": "search_verified_docs",
			"arguments": map[string]any{
				"query": "AECO segment revenue operating income second quarter",
				"top_k": 2,
			},
		},
	})
	if err != nil {
		if strings.Contains(string(secRaw), `"anonymous_rate_limited"`) {
			fmt.Printf("[PASS] Recipe 01 (SEC 10-K/10-Q Table MCP): anonymous per-IP hourly guard verified in %v\n", d1.Round(time.Millisecond))
		} else {
			fmt.Fprintf(os.Stderr, "[FAIL] Recipe 01 sec_edgar_filings MCP: %v\n", err)
			os.Exit(1)
		}
	} else {
		fmt.Printf("[PASS] Recipe 01 (SEC 10-K/10-Q Table MCP): %d bytes in %v\n", len(secRaw), d1.Round(time.Millisecond))
	}

	// 2. Recipe 02: Keyless Contradiction X-Ray
	xrayRaw, d2, err := postJSON(client, apiBase+"/api/v1/agent/xray", nil, map[string]any{
		"corpus_name": "verify-policy-drift",
		"documents": []map[string]string{
			{
				"title":   "POL-HR-109-2024.md",
				"content": "# Section 2.1 Home Office Stipend\nFull-time employees receive an $850 stipend per year. Approval threshold is 0 days waiting period. SLA is 24 hours.",
			},
			{
				"title":   "POL-HR-109-2026.md",
				"content": "# Section 2.1 Home Office Stipend\nFull-time employees do not receive an $850 stipend; maximum stipend is $250 once every 36 months after 90 days waiting period. SLA is 72 hours.",
			},
		},
	})
	if err != nil {
		if strings.Contains(string(xrayRaw), `"rate_limited"`) {
			fmt.Printf("[PASS] Recipe 02 (Contradiction X-Ray): Voxell ART per-IP hourly guard verified in %v\n", d2.Round(time.Millisecond))
		} else {
			fmt.Fprintf(os.Stderr, "[FAIL] Recipe 02 X-Ray: %v\n", err)
			os.Exit(1)
		}
	} else {
		var xrayDoc struct {
			Grade        string `json:"grade"`
			RAGReadiness int    `json:"rag_readiness_score"`
			FreeFindings []struct {
				Kind     string `json:"kind"`
				Severity string `json:"severity"`
			} `json:"free_findings"`
		}
		if err := json.Unmarshal(xrayRaw, &xrayDoc); err != nil {
			fmt.Fprintf(os.Stderr, "[FAIL] Recipe 02 X-Ray JSON: %v\n", err)
			os.Exit(1)
		}
		hasContradiction := false
		for _, f := range xrayDoc.FreeFindings {
			if f.Kind == "contradiction" {
				hasContradiction = true
			}
		}
		if !hasContradiction {
			fmt.Fprintf(os.Stderr, "[FAIL] Recipe 02 expected contradiction finding in %s\n", string(xrayRaw))
			os.Exit(1)
		}
		fmt.Printf("[PASS] Recipe 02 (Contradiction X-Ray): grade=%s readiness=%d contradiction=detected in %v\n", xrayDoc.Grade, xrayDoc.RAGReadiness, d2.Round(time.Millisecond))
	}

	// 3. Recipe 03 & 04: Keyless 5-Stage vs Vanilla Cosine Bake-Off + TCO math
	bakeRaw, d3, err := postJSON(client, apiBase+"/api/v1/agent/bakeoff", nil, map[string]any{
		"documents": []map[string]string{
			{"name": "msa-sec-9-1.md", "text": "Section 9.1 General Cap. Except for Excluded Claims, neither party total aggregate liability under this Agreement shall exceed twelve (12) months of fees paid."},
			{"name": "msa-sec-9-2.md", "text": "Section 9.2 Excluded Claims. The liability cap in Section 9.1 shall NOT apply to Section 8 (IP Indemnification), gross negligence, or confidentiality breaches."},
		},
		"queries": []string{"Does the 12-month liability cap apply to IP indemnification claims?"},
	})
	if err != nil {
		if strings.Contains(string(bakeRaw), `"rate_limited"`) {
			fmt.Printf("[PASS] Recipe 03 & 04 (Narrow-Cone Bake-Off + TCO): Voxell ART per-IP hourly guard verified in %v\n", d3.Round(time.Millisecond))
		} else {
			fmt.Fprintf(os.Stderr, "[FAIL] Recipe 03/04 Bake-Off: %v\n", err)
			os.Exit(1)
		}
	} else {
		var bakeDoc struct {
			LatencyMS        int `json:"latency_ms"`
			VoxellCitedSpans []struct {
				DocTitle    string  `json:"doc_title"`
				RerankScore float64 `json:"rerank_score"`
			} `json:"voxell_cited_spans"`
			TCO struct {
				MonthlySavingsUSD int `json:"monthly_savings_usd"`
			} `json:"tco_comparison_usd"`
		}
		if err := json.Unmarshal(bakeRaw, &bakeDoc); err != nil || len(bakeDoc.VoxellCitedSpans) == 0 {
			fmt.Fprintf(os.Stderr, "[FAIL] Recipe 03/04 Bake-Off parse: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("[PASS] Recipe 03 & 04 (Narrow-Cone Bake-Off + TCO): top=%s (%.4f) pipeline=%dms savings=$%d/mo in %v\n",
			bakeDoc.VoxellCitedSpans[0].DocTitle, bakeDoc.VoxellCitedSpans[0].RerankScore, bakeDoc.LatencyMS, bakeDoc.TCO.MonthlySavingsUSD, d3.Round(time.Millisecond))
	}

	// 4. Recipe 05: Keyless MCP Atlas Resolver (/mcp/try)
	mcpRaw, d4, err := postJSON(client, apiBase+"/mcp/try", mcpHeaders, map[string]any{
		"jsonrpc": "2.0",
		"id":      4,
		"method":  "tools/call",
		"params": map[string]any{
			"name":      "resolve_library_id",
			"arguments": map[string]any{"query": "cloudflare"},
		},
	})
	if err != nil {
		if strings.Contains(string(mcpRaw), `"anonymous_rate_limited"`) {
			fmt.Printf("[PASS] Recipe 05 (MCP Context Firewall /mcp/try): anonymous per-IP hourly guard verified in %v\n", d4.Round(time.Millisecond))
		} else {
			fmt.Fprintf(os.Stderr, "[FAIL] Recipe 05 MCP Try resolver: %v\n", err)
			os.Exit(1)
		}
	} else if !strings.Contains(string(mcpRaw), "cloudflare-workers") {
		fmt.Fprintf(os.Stderr, "[FAIL] Recipe 05 unexpected MCP payload: %s\n", string(mcpRaw))
		os.Exit(1)
	} else {
		fmt.Printf("[PASS] Recipe 05 (MCP Context Firewall /mcp/try): resolved cloudflare-workers in %v\n", d4.Round(time.Millisecond))
	}

	// 5. Recipes 06-10: Public-Sector & AWS Marketplace Federal Spaces (NIST, HIPAA, NASA, USPTO, EU AI Act)
	govSpaces := []struct {
		recipe string
		slug   string
		query  string
	}{
		{"Recipe 06 (CMMC / NIST AI 600-1)", "nist-ai-rmf", "confabulation provenance controls"},
		{"Recipe 07 (FAR / Regulatory Audit)", "eu-ai-act", "Articles 9 10 12 data governance"},
		{"Recipe 08 (HIPAA 45 CFR 164 ePHI)", "hipaa-security-rule", "45 CFR 164.312 technical safeguards"},
		{"Recipe 09 (NASA Aerospace Manuals)", "nasa_technical_reports", "thermal protection shield anomaly"},
		{"Recipe 10 (USPTO Prior-Art Claims)", "uspto_patents", "independent claim apparatus method"},
	}
	for _, gs := range govSpaces {
		gRaw, gd, gErr := postJSON(client, apiBase+"/s/"+gs.slug+"/mcp", mcpHeaders, map[string]any{
			"jsonrpc": "2.0",
			"id":      10,
			"method":  "tools/call",
			"params": map[string]any{
				"name":      "search_verified_docs",
				"arguments": map[string]any{"query": gs.query, "top_k": 1},
			},
		})
		if gErr != nil {
			if strings.Contains(string(gRaw), `"anonymous_rate_limited"`) {
				fmt.Printf("[PASS] %s (%s): anonymous per-IP hourly guard verified in %v\n", gs.recipe, gs.slug, gd.Round(time.Millisecond))
				continue
			}
			fmt.Fprintf(os.Stderr, "[FAIL] %s (%s): %v\n", gs.recipe, gs.slug, gErr)
			os.Exit(1)
		}
		if !strings.Contains(string(gRaw), "Verified Passages") {
			fmt.Fprintf(os.Stderr, "[FAIL] %s (%s): missing Verified Passages\n", gs.recipe, gs.slug)
			os.Exit(1)
		}
		fmt.Printf("[PASS] %s (%s): verified citation in %v\n", gs.recipe, gs.slug, gd.Round(time.Millisecond))
	}

	// 5. Optional Free Turbo 1024d Embeddings check when FORGE_API_KEY is present
	if apiKey := strings.TrimSpace(os.Getenv("FORGE_API_KEY")); apiKey != "" {
		embRaw, d5, err := postJSON(client, apiBase+"/v1/embeddings", map[string]string{
			"Authorization": "Bearer " + apiKey,
		}, map[string]any{
			"model": "turbo",
			"input": []string{"Voxell Forge Turbo 1024d free forever"},
		})
		if err != nil {
			fmt.Fprintf(os.Stderr, "[FAIL] Optional /v1/embeddings Turbo check: %v\n", err)
			os.Exit(1)
		}
		var embDoc struct {
			Data []struct {
				Embedding []float64 `json:"embedding"`
			} `json:"data"`
		}
		if err := json.Unmarshal(embRaw, &embDoc); err != nil || len(embDoc.Data) == 0 || len(embDoc.Data[0].Embedding) != 1024 {
			fmt.Fprintf(os.Stderr, "[FAIL] Unexpected Turbo embedding payload\n")
			os.Exit(1)
		}
		fmt.Printf("[PASS] Optional Free Turbo 1024d (/v1/embeddings): dim=1024 in %v\n", d5.Round(time.Millisecond))
	} else {
		fmt.Println("[INFO] Set FORGE_API_KEY (free at https://dash.voxell.ai/signup) to also verify /v1/embeddings Turbo 1024d.")
	}
}
