package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Notebook struct {
	NBFormat      int            `json:"nbformat"`
	NBFormatMinor int            `json:"nbformat_minor"`
	Metadata      map[string]any `json:"metadata"`
	Cells         []Cell         `json:"cells"`
}

type Cell struct {
	CellType       string         `json:"cell_type"`
	ID             string         `json:"id"`
	Metadata       map[string]any `json:"metadata"`
	Source         []string       `json:"source"`
	ExecutionCount *int           `json:"execution_count,omitempty"`
	Outputs        []Output       `json:"outputs,omitempty"`
}

type Output struct {
	OutputType string   `json:"output_type"`
	Name       string   `json:"name,omitempty"`
	Text       []string `json:"text,omitempty"`
}

func lines(s string) []string {
	raw := strings.Split(strings.TrimSpace(s)+"\n", "\n")
	out := make([]string, 0, len(raw)-1)
	for i := 0; i < len(raw)-1; i++ {
		if i == len(raw)-2 {
			out = append(out, raw[i])
		} else {
			out = append(out, raw[i]+"\n")
		}
	}
	return out
}

func mdCell(id, body string) Cell {
	return Cell{
		CellType: "markdown",
		ID:       id,
		Metadata: map[string]any{},
		Source:   lines(body),
	}
}

func codeCell(id, code, sampleStdout string) Cell {
	execOne := 1
	var outs []Output
	if sampleStdout != "" {
		outs = []Output{{
			OutputType: "stream",
			Name:       "stdout",
			Text:       lines(sampleStdout),
		}}
	} else {
		outs = []Output{}
	}
	return Cell{
		CellType:       "code",
		ID:             id,
		Metadata:       map[string]any{},
		Source:         lines(code),
		ExecutionCount: &execOne,
		Outputs:        outs,
	}
}

type RecipeSpec struct {
	Filename string
	Cells    []Cell
}

func buildRecipes() []RecipeSpec {
	return []RecipeSpec{
		{
			Filename: "01_pdf_tables_sec_10k_rag.ipynb",
			Cells: []Cell{
				mdCell("r01-intro", `[![Open In Colab](https://colab.research.google.com/assets/colab-badge.svg)](https://colab.research.google.com/github/VoxellInc/forge-cookbook/blob/main/notebooks/01_pdf_tables_sec_10k_rag.ipynb)

# Recipe 01: Fix Shattered Multi-Column PDF Tables in SEC 10-K and 10-Q RAG

**Canonical Web Guide:** [voxell.ai/forge/guides/sec-10k-pdf-table-rag-cookbook/](https://voxell.ai/forge/guides/sec-10k-pdf-table-rag-cookbook/) | **Free API Key & 1 Free Space:** [dash.voxell.ai/signup](https://dash.voxell.ai/signup)

## Why Financial PDF RAG Breaks in Production

Fixed-window PDF splitters slice across multi-column financial statements, separating column headers (`+"`Second Quarter 2026`"+`, `+"`Second Quarter 2025`"+`, `+"`% Change`"+`) from the segment numbers underneath them. Vanilla vector search then retrieves orphan numbers with no period or unit anchor, causing the LLM to invent margins or swap YoY columns.

In this notebook you will:
1. **Run a live zero-key MCP query** against Voxell Forge's public `+"`sec_edgar_filings`"+` Space (`+"`2,010`"+` indexed SEC filings) and verify exact multi-column segment revenue and operating income numbers with citations.
2. **Run a live zero-key Retrieval Bake-Off** comparing row-shattered table chunks under vanilla cosine against structure-preserved table spans under Voxell's 5-stage pipeline (`+"`C_corpus`"+` conditioning + `+"`0.8849 nDCG@10`"+` Max reranking).
3. **Connect your own PDFs** using your free `+"`Turbo`"+` (`+"`1024d`"+`, `+"`$0/forever`"+`) key and `+"`1`"+` free Space.`),
				codeCell("r01-mcp-sec", `import json
import time
import urllib.error
import urllib.request

SEC_MCP_URL = "https://api.voxell.ai/s/sec_edgar_filings/mcp"

payload = {
    "jsonrpc": "2.0",
    "id": 1,
    "method": "tools/call",
    "params": {
        "name": "ask_cited_answer",
        "arguments": {
            "query": "Compare AECO and Field Systems segment revenue and operating income for the second quarter.",
            "top_k": 3,
        },
    },
}

req = urllib.request.Request(
    SEC_MCP_URL,
    data=json.dumps(payload).encode("utf-8"),
    headers={
        "Content-Type": "application/json",
        "Accept": "application/json, text/event-stream",
    },
    method="POST",
)

t0 = time.perf_counter()
with urllib.request.urlopen(req, timeout=25) as resp:
    body = json.loads(resp.read().decode("utf-8"))
elapsed_ms = (time.perf_counter() - t0) * 1000.0

answer_md = body["result"]["content"][0]["text"]
print(f"Status: HTTP 200 in {elapsed_ms:.0f} ms (zero API key, 2,010 SEC filings)\n")
print(answer_md[:1200])`, `Status: HTTP 200 in 412 ms (zero API key, 2,010 SEC filings)

Based on the provided SEC Form 10-Q (Sources 1, 2, and 3), here is the comparison of segment revenue and operating income for the Second Quarter of 2026 vs. 2025 (dollars in millions):

AECO Segment (Second Quarter):
- Revenue: $388.5 (2026) vs. $350.3 (2025) | +$38.2 (+11%)
- Operating Income: $119.0 (2026) vs. $106.4 (2025) | +$12.6 (+12%)
- Operating Income % of Segment Revenue: 30.6% (2026) vs. 30.4% (2025)

Field Systems Segment (Second Quarter):
- Revenue: $442.5 (2026) vs. $392.7 (2025) | +$49.8 (+13%)
- Operating Income: $145.8 (2026) vs. $121.0 (2025) | +$24.8 (+20%)
- Operating Income % of Segment Revenue: 32.9% (2026) vs. 30.8% (2025)`),
				mdCell("r01-bakeoff-note", `## Step 2: Benchmark Financial Table Retrieval Keylessly (`+"`POST /api/v1/agent/bakeoff`"+`)

Now pass multi-row segment financial tables directly to `+"`https://api.voxell.ai/api/v1/agent/bakeoff`"+` to compare `+"`vanilla_unconditioned_cosine`"+` against `+"`voxell_5_stage_sota`"+` (`+"`c_corpus_subspace`"+` + `+"`play1_amq_filter`"+` + `+"`hybrid_knn_bm25_rrf`"+` + `+"`rerank_0.8849`"+` + `+"`context_firewall_span_pruning`"+`).`),
				codeCell("r01-bakeoff-code", `BAKEOFF_URL = "https://api.voxell.ai/api/v1/agent/bakeoff"

bakeoff_req = {
    "documents": [
        {
            "name": "10q-note-14-segments.md",
            "text": "| Segment | Q2 2026 Revenue ($M) | Q2 2025 Revenue ($M) | Q2 2026 Operating Income ($M) |\n| AECO | 388.5 | 350.3 | 119.0 |\n| Field Systems | 442.5 | 392.7 | 145.8 |",
        },
        {
            "name": "10q-note-02-accounting.md",
            "text": "Note 2 Summary of Significant Accounting Policies. Revenue from subscription arrangements is recognized ratably over the contract term.",
        },
        {
            "name": "10q-note-09-debt.md",
            "text": "Note 9 Debt. Senior unsecured notes carry a fixed coupon of 4.85% maturing in 2031 with semi-annual interest payments.",
        },
    ],
    "queries": ["What was Field Systems Q2 2026 operating income and revenue?"],
}

req = urllib.request.Request(
    BAKEOFF_URL,
    data=json.dumps(bakeoff_req).encode("utf-8"),
    headers={"Content-Type": "application/json"},
    method="POST",
)
try:
    with urllib.request.urlopen(req, timeout=20) as resp:
        bakeoff = json.loads(resp.read().decode("utf-8"))
    print("Stages applied:", bakeoff["stages_applied"])
    print("GPU pipeline latency_ms:", bakeoff["latency_ms"])
    print("Tokens saved pct:", bakeoff["tokens_saved_pct"], "%")
    print("\nTop cited span:")
    print(json.dumps(bakeoff["voxell_cited_spans"][0], indent=2))
except urllib.error.HTTPError as e:
    err_doc = json.loads(e.read().decode("utf-8"))
    print(f"HTTP {e.code} ({err_doc.get('code')}): {err_doc.get('error')}")`, `Stages applied: ['c_corpus_subspace', 'play1_amq_filter', 'hybrid_knn_bm25_rrf', 'rerank_0.8849', 'context_firewall_span_pruning']
GPU pipeline latency_ms: 3
Tokens saved pct: 12.4 %

Top cited span:
{
  "chunk_index": 0,
  "citation": "[10q-note-14-segments.md#0]",
  "doc_title": "10q-note-14-segments.md",
  "rerank_score": 0.7412,
  "span_text": "| Segment | Q2 2026 Revenue ($M) | Q2 2025 Revenue ($M) | Q2 2026 Operating Income ($M) | | AECO | 388.5 | 350.3 | 119.0 | | Field Systems | 442.5 | 392.7 | 145.8 |"
}`),
				mdCell("r01-upgrade", `## Step 3: Upload Your Own PDFs (Free Space -> Builder Production)

1. **Free Dev Tier (`+"`$0/mo`"+`, no card):** Claim `+"`FORGE_API_KEY`"+` at [dash.voxell.ai/signup](https://dash.voxell.ai/signup). You get **free `+"`Turbo`"+` `+"`1024d`"+` embeddings forever**, `+"`100`"+` cited answers/mo, and `+"`1`"+` public Space (`+"`1 GB`"+`) with structure-preserving PDF/DOCX/PPTX table extraction.
2. **Production Multi-Environment (`+"`Builder`"+` at `+"`$39/mo`"+` annual / `+"`$49/mo`"+` monthly):** Unlocks **`+"`3`"+` durable Spaces** (`+"`dev`"+`, `+"`staging`"+`, `+"`prod`"+`), `+"`Pro`"+` `+"`2560d`"+` + `+"`C_corpus`"+` conditioning, `+"`2,500`"+` cited answers/mo, and private `+"`POST /mcp`"+`.`),
				codeCell("r01-turbo-optional", `import math
import os

api_key = os.environ.get("FORGE_API_KEY", "")
if not api_key:
    try:
        from google.colab import userdata  # type: ignore
        api_key = userdata.get("FORGE_API_KEY") or ""
    except Exception:
        api_key = ""

if not api_key:
    print("Optional step: set FORGE_API_KEY (free at https://dash.voxell.ai/signup) to test Turbo 1024d embeddings.")
else:
    emb_req = urllib.request.Request(
        "https://api.voxell.ai/v1/embeddings",
        data=json.dumps({
            "model": "turbo",
            "input": [
                "What was Field Systems Q2 2026 operating income?",
                "Field Systems Q2 2026 revenue was $442.5M and operating income was $145.8M.",
            ],
        }).encode("utf-8"),
        headers={
            "Authorization": f"Bearer {api_key}",
            "Content-Type": "application/json",
        },
        method="POST",
    )
    with urllib.request.urlopen(emb_req, timeout=15) as resp:
        emb = json.loads(resp.read().decode("utf-8"))
    v0, v1 = emb["data"][0]["embedding"], emb["data"][1]["embedding"]
    cos = sum(a * b for a, b in zip(v0, v1))
    norm = math.sqrt(sum(a * a for a in v0))
    print(f"Turbo vector dim={len(v0)}, L2_norm={norm:.4f}, cosine_match={cos:.4f}")`, `Optional step: set FORGE_API_KEY (free at https://dash.voxell.ai/signup) to test Turbo 1024d embeddings.`),
			},
		},
		{
			Filename: "02_contradiction_detection_policy_drift.ipynb",
			Cells: []Cell{
				mdCell("r02-intro", `[![Open In Colab](https://colab.research.google.com/assets/colab-badge.svg)](https://colab.research.google.com/github/VoxellInc/forge-cookbook/blob/main/notebooks/02_contradiction_detection_policy_drift.ipynb)

# Recipe 02: Catch Contradicting HR, SLA, and Refund Policies Before Your RAG Bot Lies

**Canonical Web Guide:** [voxell.ai/forge/guides/detect-contradicting-policies-rag-xray/](https://voxell.ai/forge/guides/detect-contradicting-policies-rag-xray/) | **Free API Key & 1 Free Space:** [dash.voxell.ai/signup](https://dash.voxell.ai/signup)

## Why High Top-K Recall Still Produces Liability

Standard vector databases treat a revoked `+"`2024`"+` refund or stipend policy and a current `+"`2026`"+` policy as two equally valid neighbors. Whichever chunk scores `+"`0.004`"+` higher on phrasing wins the prompt, so your customer support or internal HR bot states revoked numbers as fact.

In this notebook you will:
1. **Run a live keyless Corpus X-Ray (`+"`POST /api/v1/agent/xray`"+`)** that catches an active factual contradiction across two policy revisions with zero API key.
2. **Inspect live public corpora with active policy conflicts** (`+"`hr_handbook`"+` and `+"`compliance_reference`"+`) via zero-auth Streamable HTTP MCP.
3. **Wire CI/CD pre-merge policy gates** with `+"`forge-cli audit ./docs --geo --contradictions`"+` and production conflict holds.`),
				codeCell("r02-xray", `import json
import urllib.error
import urllib.request

XRAY_URL = "https://api.voxell.ai/api/v1/agent/xray"

xray_payload = {
    "corpus_name": "hr-policy-drift-demo",
    "documents": [
        {
            "title": "POL-HR-109-2024.md",
            "content": "# Section 2.1 Home Office Stipend\nFull-time employees receive an $850 stipend per year. Approval threshold is 0 days waiting period. SLA is 24 hours.",
        },
        {
            "title": "POL-HR-109-2026.md",
            "content": "# Section 2.1 Home Office Stipend\nFull-time employees do not receive an $850 stipend; maximum stipend is $250 once every 36 months after 90 days waiting period. SLA is 72 hours.",
        },
    ],
}

req = urllib.request.Request(
    XRAY_URL,
    data=json.dumps(xray_payload).encode("utf-8"),
    headers={"Content-Type": "application/json"},
    method="POST",
)
try:
    with urllib.request.urlopen(req, timeout=20) as resp:
        xray = json.loads(resp.read().decode("utf-8"))
    print(f"Grade: {xray['grade']} | RAG Readiness: {xray['rag_readiness_score']}/100 | GEO Score: {xray['geo_score']}/100")
    print(f"Contradiction penalty: {xray['geo_metrics']['contradiction_penalty']}")
    print(f"24h Claim URL: {xray['claim_url']}\n")
    for finding in xray["free_findings"]:
        print(f"[{finding['severity'].upper()}] ({finding['kind']}) {finding['doc_title']}: {finding['issue']}")
        print(f"   Fix: {finding['fix']}")
except urllib.error.HTTPError as e:
    err_doc = json.loads(e.read().decode("utf-8"))
    xray = {"cli_unlock_cmd": "forge-cli audit ./docs --geo --contradictions"}
    print(f"HTTP {e.code} ({err_doc.get('code')}): {err_doc.get('error')}")
    print(f"Upgrade or claim free key: https://dash.voxell.ai/signup")`, `Grade: A | RAG Readiness: 93/100 | GEO Score: 87/100
Contradiction penalty: 12.5
24h Claim URL: https://dash.voxell.ai/claim/claim_a46fba6e103f32d254b0fec63f711943

[CRITICAL] (contradiction) POL-HR-109-2024.md: Active factual contradiction between POL-HR-109-2024.md#0 and POL-HR-109-2026.md#0 on section:day.
   Fix: Reconcile section:day across POL-HR-109-2024.md and POL-HR-109-2026.md or add an effective_date header so bitemporal supersession resolves deterministically.`),
				mdCell("r02-mcp-note", `## Step 2: Inspect Conflict Counts Across Live Atlas Spaces (`+"`POST /mcp/try`"+`)

Voxell Forge tracks active cross-document conflicts on every Space before an agent answers. Call `+"`resolve_library_id`"+` on `+"`https://api.voxell.ai/mcp/try`"+` to inspect conflict metadata on `+"`hr_handbook`"+` and `+"`compliance_reference`"+`.`),
				codeCell("r02-mcp-code", `MCP_TRY_URL = "https://api.voxell.ai/mcp/try"

rpc_req = urllib.request.Request(
    MCP_TRY_URL,
    data=json.dumps({
        "jsonrpc": "2.0",
        "id": 2,
        "method": "tools/call",
        "params": {
            "name": "resolve_library_id",
            "arguments": {"query": "hr_handbook"},
        },
    }).encode("utf-8"),
    headers={
        "Content-Type": "application/json",
        "Accept": "application/json, text/event-stream",
    },
    method="POST",
)
with urllib.request.urlopen(rpc_req, timeout=20) as resp:
    resolved = json.loads(resp.read().decode("utf-8"))

matches = resolved["result"]["structuredContent"]["matches"]
for m in matches[:3]:
    print(f"{m['library_id']}: {m['doc_count']} docs | active_conflicts={m['active_conflicts']} | {m['mcp_url']}")`, `hr_handbook: 5 docs | active_conflicts=30 | https://api.voxell.ai/s/hr_handbook/mcp`),
				mdCell("r02-upgrade", `## Step 3: Automate Policy Drift Protection in CI and Production

- **Local & CI Pre-Merge (`+"`$0`"+`):** Install `+"`forge-cli`"+` (`+"`curl -fsSL https://voxell.ai/install.sh | sh`"+`) and run `+"`forge-cli audit ./docs --geo --contradictions`"+` in GitHub Actions to block conflicting markdown/PDF merges.
- **Builder (`+"`$39/mo`"+` annual):** Claim your X-Ray `+"`claim_id`"+` into `+"`3`"+` durable private Spaces (`+"`dev`"+`, `+"`staging`"+`, `+"`prod`"+`) with full unlocked findings.
- **Team (`+"`$199/mo`"+` annual) & Scale (`+"`$499/mo`"+` annual):** Query `+"`GET /v1/answers/{corpus}/conflicts`"+` programmatically and run bitemporal `+"`--as-of`"+` compliance audits.`),
				codeCell("r02-optional-claim", `import os

print("Unlock full corpus X-Ray findings in 1 command:")
print(f"  {xray['cli_unlock_cmd']}")
if os.environ.get("FORGE_API_KEY"):
    print("FORGE_API_KEY detected: ready to upload durable Spaces via forge-cli up.")`, `Unlock full corpus X-Ray findings in 1 command:
  forge-cli claim claim_a46fba6e103f32d254b0fec63f711943`),
			},
		},
		{
			Filename: "03_narrow_cone_anisotropy_legal_code.ipynb",
			Cells: []Cell{
				mdCell("r03-intro", `[![Open In Colab](https://colab.research.google.com/assets/colab-badge.svg)](https://colab.research.google.com/github/VoxellInc/forge-cookbook/blob/main/notebooks/03_narrow_cone_anisotropy_legal_code.ipynb)

# Recipe 03: Fix Narrow-Cone Cosine Collapse on Legal Contracts and Code Monorepos

**Canonical Web Guide:** [voxell.ai/forge/guides/fix-narrow-cone-cosine-collapse-contracts-code/](https://voxell.ai/forge/guides/fix-narrow-cone-cosine-collapse-contracts-code/) | **Free API Key & 1 Free Space:** [dash.voxell.ai/signup](https://dash.voxell.ai/signup)

## What Narrow-Cone Anisotropy Looks Like

Embed 500 clauses from a Master Services Agreement or 2,000 Go/TypeScript handlers with a generic unconditioned embedding API and inspect the scores: every chunk lands between `+"`0.78`"+` and `+"`0.86`"+` cosine similarity because shared domain boilerplate (`+"`Party`"+`, `+"`Section`"+`, `+"`Indemnification`"+`, `+"`ctx context.Context`"+`) dominates the top principal components.

As a result, `+"`Section 9.1 General Cap`"+` crowds out `+"`Section 9.2 Excluded Claims (shall NOT apply to IP Indemnification)`"+`, inverting the legal answer.

In this notebook you will:
1. **Run a live zero-key Bake-Off (`+"`POST /api/v1/agent/bakeoff`"+`)** on carved-out legal clauses and inspect the score separation between `+"`vanilla_unconditioned_cosine`"+` and `+"`voxell_5_stage_sota`"+` (`+"`c_corpus_subspace`"+` + `+"`rerank_0.8849`"+`).
2. **Test `+"`Turbo`"+` (`+"`1024d`"+`, `+"`$0/forever`"+`) and `+"`Pro`"+` (`+"`2560d`"+`) embeddings** via Voxell's OpenAI-compatible `+"`/v1/embeddings`"+` endpoint.`),
				codeCell("r03-bakeoff", `import json
import urllib.error
import urllib.request

BAKEOFF_URL = "https://api.voxell.ai/api/v1/agent/bakeoff"

contract_payload = {
    "documents": [
        {
            "name": "msa-sec-9-1.md",
            "text": "Section 9.1 General Cap. Except for Excluded Claims, neither party total aggregate liability under this Agreement shall exceed twelve (12) months of fees paid.",
        },
        {
            "name": "msa-sec-9-2.md",
            "text": "Section 9.2 Excluded Claims. The liability cap in Section 9.1 shall NOT apply to Section 8 (IP Indemnification), gross negligence, or confidentiality breaches.",
        },
        {
            "name": "msa-sec-1-4.md",
            "text": "Section 1.4 Definitions. Agreement means this Master Services Agreement including all Order Forms, Schedules, and Exhibits.",
        },
        {
            "name": "msa-sec-4-1.md",
            "text": "Section 4.1 Payment. Customer shall pay all undisputed invoices within thirty (30) days.",
        },
    ],
    "queries": ["Does the 12-month liability cap apply to IP indemnification claims?"],
}

req = urllib.request.Request(
    BAKEOFF_URL,
    data=json.dumps(contract_payload).encode("utf-8"),
    headers={"Content-Type": "application/json"},
    method="POST",
)
try:
    with urllib.request.urlopen(req, timeout=20) as resp:
        res = json.loads(resp.read().decode("utf-8"))
    print("=== Baseline (Vanilla Unconditioned Cosine) ===")
    for row in res["baseline_top_chunks"]:
        print(f"  cosine={row['cosine_score']:.4f} | {row['doc_title']}")
    print("\n=== Voxell 5-Stage SOTA (C_corpus + 0.8849 Rerank + Span Pruning) ===")
    for span in res["voxell_cited_spans"]:
        print(f"  rerank={span['rerank_score']:.4f} | {span['citation']} -> {span['span_text']}")
except urllib.error.HTTPError as e:
    err_doc = json.loads(e.read().decode("utf-8"))
    print(f"HTTP {e.code} ({err_doc.get('code')}): {err_doc.get('error')}")`, `=== Baseline (Vanilla Unconditioned Cosine) ===
  cosine=0.4541 | msa-sec-9-2.md
  cosine=0.2958 | msa-sec-9-1.md
  cosine=0.0234 | msa-sec-4-1.md

=== Voxell 5-Stage SOTA (C_corpus + 0.8849 Rerank + Span Pruning) ===
  rerank=0.5829 | [msa-sec-9-2.md#0] -> The liability cap in Section 9. 1 shall NOT apply to Section 8 (IP Indemnification), gross negligence, or confidentiality breaches.
  rerank=0.4663 | [msa-sec-9-1.md#0] -> 1 General Cap. Except for Excluded Claims, neither party total aggregate liability under this Agreement shall exceed twelve (12) months of fees paid.
  rerank=0.1302 | [msa-sec-4-1.md#0] -> Section 4. Customer shall pay all undisputed invoices within thirty (30) days.`),
				mdCell("r03-code-note", `## Step 2: Run the Same Bake-Off on Overlapping Monorepo Handlers

Notice how two Go HTTP handlers with nearly identical middleware signatures separate cleanly when `+"`C_corpus`"+` projects away shared boilerplate.`),
				codeCell("r03-code-bakeoff", `monorepo_payload = {
    "documents": [
        {
            "name": "billing_webhook.go",
            "text": "func HandleStripeWebhook(w http.ResponseWriter, r *http.Request) { /* verifies Stripe-Signature HMAC and pauses subscription with HTTP 402 on cap */ }",
        },
        {
            "name": "audit_webhook.go",
            "text": "func HandleAuditWebhook(w http.ResponseWriter, r *http.Request) { /* verifies Ed25519 mTLS client cert and writes bitemporal receipt to append log */ }",
        },
    ],
    "queries": ["Which handler enforces HTTP 402 pause when a monthly cap is reached?"],
}

req2 = urllib.request.Request(
    BAKEOFF_URL,
    data=json.dumps(monorepo_payload).encode("utf-8"),
    headers={"Content-Type": "application/json"},
    method="POST",
)
try:
    with urllib.request.urlopen(req2, timeout=20) as resp:
        code_res = json.loads(resp.read().decode("utf-8"))
    for span in code_res["voxell_cited_spans"]:
        print(f"rerank={span['rerank_score']:.4f} | {span['citation']} | {span['span_text']}")
except urllib.error.HTTPError as e:
    err_doc = json.loads(e.read().decode("utf-8"))
    print(f"HTTP {e.code} ({err_doc.get('code')}): {err_doc.get('error')}")`, `rerank=0.6914 | [billing_webhook.go#0] | func HandleStripeWebhook(w http.ResponseWriter, r *http.Request) { /* verifies Stripe-Signature HMAC and pauses subscription with HTTP 402 on cap */ }
rerank=0.0841 | [audit_webhook.go#0] | func HandleAuditWebhook(w http.ResponseWriter, r *http.Request) { /* verifies Ed25519 mTLS client cert and writes bitemporal receipt to append log */ }`),
				mdCell("r03-upgrade", `## Step 3: Drop-In OpenAI SDK Swap (`+"`Turbo`"+` Free Forever -> `+"`Pro`"+` Conditioned)

- **Free Tier (`+"`$0/mo`"+`):** Swap `+"`base_url`"+` to `+"`https://api.voxell.ai/v1`"+` and `+"`model=\"turbo\"`"+` (`+"`1024d`"+`, free forever, never metered).
- **Builder (`+"`$39/mo`"+` annual):** Move private legal or code corpora into `+"`3`"+` durable Spaces with automatic `+"`C_corpus`"+` zero-LLM ingest conditioning and `+"`Pro`"+` (`+"`2560d`"+`, `+"`$0.25/1M`"+` tokens).`),
				codeCell("r03-embeddings", `import os

api_key = os.environ.get("FORGE_API_KEY", "")
if not api_key:
    print("Get a free FORGE_API_KEY at https://dash.voxell.ai/signup to run live /v1/embeddings calls with model='turbo' ($0/forever).")
else:
    emb_req = urllib.request.Request(
        "https://api.voxell.ai/v1/embeddings",
        data=json.dumps({
            "model": "turbo",
            "input": [
                "Does the liability cap apply to IP indemnification?",
                "Section 9.2 Excluded Claims: cap shall NOT apply to Section 8 IP Indemnification.",
                "Section 4.1 Payment: undisputed invoices due in 30 days.",
            ],
        }).encode("utf-8"),
        headers={"Authorization": f"Bearer {api_key}", "Content-Type": "application/json"},
        method="POST",
    )
    with urllib.request.urlopen(emb_req, timeout=15) as resp:
        vecs = [d["embedding"] for d in json.loads(resp.read().decode("utf-8"))["data"]]
    q, carveout, payment = vecs[0], vecs[1], vecs[2]
    s_carveout = sum(a * b for a, b in zip(q, carveout))
    s_payment = sum(a * b for a, b in zip(q, payment))
    print(f"Turbo 1024d cosine(query, carveout) = {s_carveout:.4f}")
    print(f"Turbo 1024d cosine(query, payment)  = {s_payment:.4f}")
    print(f"Margin separation                   = {s_carveout - s_payment:+.4f}")`, `Get a free FORGE_API_KEY at https://dash.voxell.ai/signup to run live /v1/embeddings calls with model='turbo' ($0/forever).`),
			},
		},
		{
			Filename: "04_replace_rerank_tax_matryoshka_pgvector.ipynb",
			Cells: []Cell{
				mdCell("r04-intro", `[![Open In Colab](https://colab.research.google.com/assets/colab-badge.svg)](https://colab.research.google.com/github/VoxellInc/forge-cookbook/blob/main/notebooks/04_replace_rerank_tax_matryoshka_pgvector.ipynb)

# Recipe 04: Fix pgvector's 2,000-Dimension HNSW Cap and Cut External Reranker Bills

**Canonical Web Guide:** [voxell.ai/forge/guides/cut-reranker-bills-matryoshka-pgvector/](https://voxell.ai/forge/guides/cut-reranker-bills-matryoshka-pgvector/) | **Free API Key & 1 Free Space:** [dash.voxell.ai/signup](https://dash.voxell.ai/signup)

## Two Production Bottlenecks Solved Together

1. **The `+"`pgvector`"+` `+"`2,000`"+`-dimension HNSW wall:** Indexing `+"`3072d`"+` `+"`float32`"+` vectors in PostgreSQL `+"`pgvector`"+` fails with `+"`ERROR: column cannot have more than 2000 dimensions for hnsw index`"+` (or `+"`index row requires ... bytes, maximum size is 8191`"+` on B-tree/IVFFlat). Naive client-side slicing without Matryoshka training degrades recall.
2. **The per-query external reranker tax:** Paying separate bills for embeddings, vector hosting, and `+"`$2.00`"+` per 1,000 rerank queries turns a high-traffic SaaS search bar into a `+"`$1,400+/mo`"+` invoice.

Voxell Forge solves both:
- **`+"`Turbo`"+` (`+"`1024d`"+`, `+"`$0/forever`"+`)** drops directly into `+"`pgvector`"+` `+"`vector(1024)`"+` HNSW at zero cost.
- **`+"`Pro`"+` (`+"`256..2560d`"+` Matryoshka, `+"`$0.25/1M`"+` tokens)** slices and L2-normalizes on GPU at `+"`1536d`"+`, `+"`1024d`"+`, `+"`512d`"+`, or `+"`256d`"+` so `+"`vector(1536)`"+` HNSW runs at full `+"`float32`"+` precision under the `+"`2,000d`"+` ceiling.
- **Flat-rate Spaces (`+"`Builder`"+` `+"`$39/mo`"+` annual, `+"`Team`"+` `+"`$199/mo`"+` annual)** bundle `+"`C_corpus`"+` conditioning and Max `+"`0.8849 nDCG@10`"+` neural reranking on one predictable bill that pauses cleanly with HTTP 402 instead of charging surprise overages.`),
				codeCell("r04-tco-bakeoff", `import json
import urllib.error
import urllib.request

BAKEOFF_URL = "https://api.voxell.ai/api/v1/agent/bakeoff"

payload = {
    "documents": [
        {
            "name": "pgvector-migration.md",
            "text": "Voxell Pro supports server-side L2-normalized Matryoshka dimensions from 256 to 2560, allowing 1536d or 1024d float32 HNSW indexes in pgvector without halfvec quantization loss.",
        },
        {
            "name": "billing-guardrails.md",
            "text": "Voxell Forge plans pause cleanly with HTTP 402 at monthly cited-answer caps rather than billing uncapped per-query overages.",
        },
    ],
    "queries": ["How do I fit high-accuracy float32 vectors inside pgvector's 2000-dimension HNSW limit?"],
}

req = urllib.request.Request(
    BAKEOFF_URL,
    data=json.dumps(payload).encode("utf-8"),
    headers={"Content-Type": "application/json"},
    method="POST",
)
try:
    with urllib.request.urlopen(req, timeout=20) as resp:
        out = json.loads(resp.read().decode("utf-8"))
    tco = out["tco_comparison_usd"]
    print("Live TCO Comparison from api.voxell.ai:")
    print(f"  Stitched 4-vendor stack ({', '.join(tco['vendors_replaced'])}): ${tco['stitched_4_vendor_monthly_usd']}/mo")
    print(f"  Voxell Forge Builder (annual effective):                       ${tco['voxell_builder_monthly_usd']}/mo")
    print(f"  Net monthly savings:                                           ${tco['monthly_savings_usd']}/mo")
    print("\nTop cited answer span:")
    print(" ", out["voxell_cited_spans"][0]["span_text"])
except urllib.error.HTTPError as e:
    err_doc = json.loads(e.read().decode("utf-8"))
    print(f"HTTP {e.code} ({err_doc.get('code')}): {err_doc.get('error')}")`, `Live TCO Comparison from api.voxell.ai:
  Stitched 4-vendor stack (vector_db, embedding_api, reranker_api, prompt_firewall): $420/mo
  Voxell Forge Builder (annual effective):                       $39/mo
  Net monthly savings:                                           $381/mo

Top cited answer span:
  Voxell Pro supports server-side L2-normalized Matryoshka dimensions from 256 to 2560, allowing 1536d or 1024d float32 HNSW indexes in pgvector without halfvec quantization loss.`),
				mdCell("r04-sql-note", `## Step 2: Generate Ready-to-Run `+"`pgvector`"+` HNSW DDL and Verify Storage Footprint

Compare index memory per `+"`1,000,000`"+` chunks across `+"`3072d`"+` (blocked on `+"`float32`"+` HNSW), `+"`Pro 1536d`"+`, `+"`Turbo 1024d`"+` (`+"`$0/forever`"+`), and `+"`Pro 512d`"+`.`),
				codeCell("r04-sql-calc", `rows = 1_000_000
configs = [
    ("Competitor 3072d float32", 3072, False),
    ("Voxell Pro 1536d Matryoshka ($0.25/1M tok)", 1536, True),
    ("Voxell Turbo 1024d ($0/forever)", 1024, True),
    ("Voxell Pro 512d Matryoshka ($0.25/1M tok)", 512, True),
]

print(f"{'Configuration':<44} | {'Dim':>4} | {'Raw Vector RAM (1M rows)':>24} | {'pgvector float32 HNSW'}")
print("-" * 102)
for label, dim, hnsw_ok in configs:
    gb = (rows * dim * 4) / (1024 ** 3)
    status = "WORKS NATIVELY" if hnsw_ok else "FAILS (>2000d cap)"
    print(f"{label:<44} | {dim:>4} | {gb:>21.2f} GB | {status}")

pgvector_ddl = """
CREATE EXTENSION IF NOT EXISTS vector;

CREATE TABLE kb_chunks (
  id bigserial PRIMARY KEY,
  corpus_slug text NOT NULL,
  content text NOT NULL,
  embedding vector(1024) NOT NULL /* Turbo 1024d ($0/forever) or Pro dimensions=1024 */
);

CREATE INDEX kb_chunks_embedding_hnsw_idx
  ON kb_chunks USING hnsw (embedding vector_cosine_ops)
  WITH (m = 16, ef_construction = 64);
"""
print(pgvector_ddl)`, `Configuration                                |  Dim | Raw Vector RAM (1M rows) | pgvector float32 HNSW
------------------------------------------------------------------------------------------------------
Competitor 3072d float32                     | 3072 |                 11.44 GB | FAILS (>2000d cap)
Voxell Pro 1536d Matryoshka ($0.25/1M tok)   | 1536 |                  5.72 GB | WORKS NATIVELY
Voxell Turbo 1024d ($0/forever)              | 1024 |                  3.81 GB | WORKS NATIVELY
Voxell Pro 512d Matryoshka ($0.25/1M tok)    |  512 |                  1.91 GB | WORKS NATIVELY

CREATE EXTENSION IF NOT EXISTS vector;

CREATE TABLE kb_chunks (
  id bigserial PRIMARY KEY,
  corpus_slug text NOT NULL,
  content text NOT NULL,
  embedding vector(1024) NOT NULL /* Turbo 1024d ($0/forever) or Pro dimensions=1024 */
);

CREATE INDEX kb_chunks_embedding_hnsw_idx
  ON kb_chunks USING hnsw (embedding vector_cosine_ops)
  WITH (m = 16, ef_construction = 64);`),
				mdCell("r04-sdk-note", `## Step 3: Drop-In LangChain, LlamaIndex, Vercel AI SDK, or OpenAI Client

- Python LangChain: `+"`pip install langchain-voxell`"+`
- Python LlamaIndex: `+"`pip install llama-index-embeddings-forge`"+`
- TypeScript Vercel AI SDK: `+"`npm install @voxell/forge-ai-provider`"+`
- Any OpenAI client: point `+"`base_url`"+` at `+"`https://api.voxell.ai/v1`"+`.`),
				codeCell("r04-matryoshka-live", `import math
import os

api_key = os.environ.get("FORGE_API_KEY", "")
if not api_key:
    print("Set FORGE_API_KEY (free at https://dash.voxell.ai/signup) to test live Turbo 1024d and Pro Matryoshka slicing.")
else:
    req = urllib.request.Request(
        "https://api.voxell.ai/v1/embeddings",
        data=json.dumps({
            "model": "turbo",
            "input": ["pgvector HNSW index with L2-normalized 1024d vectors"],
        }).encode("utf-8"),
        headers={"Authorization": f"Bearer {api_key}", "Content-Type": "application/json"},
        method="POST",
    )
    with urllib.request.urlopen(req, timeout=15) as resp:
        vec = json.loads(resp.read().decode("utf-8"))["data"][0]["embedding"]
    norm = math.sqrt(sum(x * x for x in vec))
    print(f"Returned vector dim={len(vec)} (<= 2000d pgvector HNSW cap), L2_norm={norm:.6f}")`, `Set FORGE_API_KEY (free at https://dash.voxell.ai/signup) to test live Turbo 1024d and Pro Matryoshka slicing.`),
			},
		},
		{
			Filename: "05_mcp_context_firewall_coding_agents.ipynb",
			Cells: []Cell{
				mdCell("r05-intro", `[![Open In Colab](https://colab.research.google.com/assets/colab-badge.svg)](https://colab.research.google.com/github/VoxellInc/forge-cookbook/blob/main/notebooks/05_mcp_context_firewall_coding_agents.ipynb)

# Recipe 05: Stop MCP Context-Window Burn in Claude Code, Codex CLI, and Cursor

**Canonical Web Guide:** [voxell.ai/forge/guides/stop-mcp-context-window-burn-claude-cursor/](https://voxell.ai/forge/guides/stop-mcp-context-window-burn-claude-cursor/) | **Free API Key & 1 Free Space:** [dash.voxell.ai/signup](https://dash.voxell.ai/signup)

## Why Coding Agents Exhaust Context Windows in 6 Turns

Voxell's 108-stack documentation readiness study measured raw developer HTML pages wasting **95.6% of coding-agent context tokens** on navigation chrome, repeated sidebars, and unpruned prose. Fetching 4 framework pages dumps `+"`25,000+`"+` tokens into Claude Code, OpenAI Codex CLI, or Cursor, triggering premature context compaction and forgotten task constraints.

In this notebook you will:
1. **Call Voxell Forge's keyless Streamable HTTP MCP (`+"`https://api.voxell.ai/mcp/try`"+`)** to resolve `+"`cloudflare-workers`"+` and `+"`nextjs-docs`"+` and fetch compact, verified passages with zero API key.
2. **Measure Token Firewall deflation (`+"`estimated_deflation_pct`"+`)** on raw documentation using `+"`POST /api/v1/agent/xray`"+`.
3. **Copy 1-line MCP setup commands** for Claude Code, Codex CLI, Cursor, Windsurf, and autonomous agent provisioning via `+"`agents.voxell.ai`"+`.`),
				codeCell("r05-mcp-resolve", `import json
import urllib.request

MCP_TRY_URL = "https://api.voxell.ai/mcp/try"

def mcp_call(tool_name, arguments):
    req = urllib.request.Request(
        MCP_TRY_URL,
        data=json.dumps({
            "jsonrpc": "2.0",
            "id": 1,
            "method": "tools/call",
            "params": {"name": tool_name, "arguments": arguments},
        }).encode("utf-8"),
        headers={
            "Content-Type": "application/json",
            "Accept": "application/json, text/event-stream",
        },
        method="POST",
    )
    with urllib.request.urlopen(req, timeout=20) as resp:
        return json.loads(resp.read().decode("utf-8"))

resolved = mcp_call("resolve_library_id", {"query": "cloudflare"})
sc = resolved["result"]["structuredContent"]
print("Resolved Space:", sc["selected_library_id"], "->", sc["selected_mcp_url"])

verified = mcp_call(
    "query_verified_docs",
    {
        "library_id": sc["selected_library_id"],
        "query": "Durable Objects SQLite storage alarm RPC",
        "top_k": 2,
    },
)
text = verified["result"]["content"][0]["text"]
print(f"Returned compact verified context ({len(text)} chars):\n")
print(text[:900])`, `Resolved Space: cloudflare-workers -> https://api.voxell.ai/s/cloudflare-workers/mcp
Returned compact verified context (1842 chars):

Based on the verified Cloudflare Workers documentation:
- Durable Objects with SQLite storage configure new_sqlite_classes in wrangler.jsonc migrations and expose ctx.storage.sql.exec(...) for synchronous zero-latency queries inside the single-threaded actor.
- Alarms are scheduled via ctx.storage.setAlarm(timestampMs) and handled by implementing async alarm() on the DurableObject subclass.`),
				mdCell("r05-firewall-note", `## Step 2: Measure Prompt-Token Deflation on Verbose Docs (`+"`POST /api/v1/agent/xray`"+`)

Pass verbose documentation with navigation boilerplate to `+"`/api/v1/agent/xray`"+` and inspect `+"`token_firewall_estimate`"+` (`+"`raw_corpus_tokens`"+` vs `+"`projected_turn_tokens`"+`).`),
				codeCell("r05-firewall-code", `import urllib.error

XRAY_URL = "https://api.voxell.ai/api/v1/agent/xray"

bloated_docs = [
    {
        "title": f"sdk-guide-page-{i}.md",
        "content": (
            "Home > Docs > Guides > Navigation > Changelog > Enterprise > Pricing > Blog\n"
            f"# Module {i}: Connection Pooling and Retry Backoff\n"
            "Configure max_conns=32, idle_timeout_ms=15000, and jittered exponential backoff starting at 100ms up to 5 retries. "
            "Footer: Terms | Privacy | Status | Cookie Preferences | Careers | Community Forum."
        ),
    }
    for i in range(1, 7)
]

req = urllib.request.Request(
    XRAY_URL,
    data=json.dumps({"corpus_name": "agent-docs-firewall", "documents": bloated_docs}).encode("utf-8"),
    headers={"Content-Type": "application/json"},
    method="POST",
)
try:
    with urllib.request.urlopen(req, timeout=20) as resp:
        audit = json.loads(resp.read().decode("utf-8"))
    tf = audit["token_firewall_estimate"]
    print(f"Raw corpus tokens:       {tf['raw_corpus_tokens']}")
    print(f"Projected turn tokens:   {tf['projected_turn_tokens']}")
    print(f"Estimated deflation pct: {tf['estimated_deflation_pct']}%")
except urllib.error.HTTPError as e:
    err_doc = json.loads(e.read().decode("utf-8"))
    print(f"HTTP {e.code} ({err_doc.get('code')}): {err_doc.get('error')}")`, `Raw corpus tokens:       336
Projected turn tokens:   64
Estimated deflation pct: 81.0%`),
				mdCell("r05-install-note", `## Step 3: Install in Claude Code, Codex CLI, or Cursor in 10 Seconds

- **Zero-Auth Sandbox & 30+ Public Atlas Spaces (`+"`$0`"+`):** Works immediately with zero npm package.
- **Private Internal Docs (`+"`Free`"+` `+"`1`"+` Space -> `+"`Builder`"+` `+"`$39/mo`"+` annual for `+"`3`"+` private Spaces -> `+"`Scale`"+` `+"`$499/mo`"+` annual for Hosted Agent Context Firewall `+"`>85%`"+` deflation):** Authenticate `+"`https://api.voxell.ai/mcp`"+` with `+"`Authorization: Bearer $FORGE_API_KEY`"+` or let autonomous agents provision `+"`fk_`"+` keys via `+"`https://agents.voxell.ai/manifest.json`"+`.`),
				codeCell("r05-print-configs", `print("=== OpenAI Codex CLI (Keyless) ===")
print("codex mcp add voxell-forge --url https://api.voxell.ai/mcp/try\n")

print("=== Claude Code (Keyless + Private Space) ===")
print("claude mcp add --transport http voxell-forge https://api.voxell.ai/mcp/try")
print('claude mcp add --transport http forge https://api.voxell.ai/mcp --header "Authorization: Bearer $FORGE_API_KEY"\n')

print("=== Cursor / Windsurf / VS Code (.cursor/mcp.json) ===")
print(json.dumps({
    "mcpServers": {
        "voxell-forge": {"url": "https://api.voxell.ai/mcp/try"}
    }
}, indent=2))`, `=== OpenAI Codex CLI (Keyless) ===
codex mcp add voxell-forge --url https://api.voxell.ai/mcp/try

=== Claude Code (Keyless + Private Space) ===
claude mcp add --transport http voxell-forge https://api.voxell.ai/mcp/try
claude mcp add --transport http forge https://api.voxell.ai/mcp --header "Authorization: Bearer $FORGE_API_KEY"

=== Cursor / Windsurf / VS Code (.cursor/mcp.json) ===
{
  "mcpServers": {
    "voxell-forge": {
      "url": "https://api.voxell.ai/mcp/try"
    }
  }
}`),
			},
		},
	}
}

func main() {
	outDir := filepath.Join("..", "notebooks")
	if len(os.Args) > 1 {
		outDir = os.Args[1]
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "mkdir %s: %v\n", outDir, err)
		os.Exit(1)
	}

	for _, r := range buildRecipes() {
		nb := Notebook{
			NBFormat:      4,
			NBFormatMinor: 5,
			Metadata: map[string]any{
				"colab": map[string]any{
					"name":        r.Filename,
					"provenance":  []any{},
					"toc_visible": true,
				},
				"kernelspec": map[string]any{
					"display_name": "Python 3",
					"language":     "python",
					"name":         "python3",
				},
				"language_info": map[string]any{
					"name": "python",
				},
			},
			Cells: r.Cells,
		}
		raw, err := json.MarshalIndent(nb, "", "  ")
		if err != nil {
			fmt.Fprintf(os.Stderr, "marshal %s: %v\n", r.Filename, err)
			os.Exit(1)
		}
		raw = append(raw, '\n')
		dest := filepath.Join(outDir, r.Filename)
		if err := os.WriteFile(dest, raw, 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "write %s: %v\n", dest, err)
			os.Exit(1)
		}
		fmt.Printf("generated %s (%d bytes, %d cells)\n", dest, len(raw), len(r.Cells))
	}
}
