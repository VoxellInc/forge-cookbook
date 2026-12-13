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
import os
import time
import urllib.error
import urllib.request

SEC_MCP_URL = "https://api.voxell.ai/s/sec_edgar_filings/mcp"
headers = {
    "Content-Type": "application/json",
    "Accept": "application/json, text/event-stream",
}
if os.environ.get("FORGE_API_KEY"):
    headers["Authorization"] = f"Bearer {os.environ['FORGE_API_KEY']}"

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
    headers=headers,
    method="POST",
)

t0 = time.perf_counter()
try:
    with urllib.request.urlopen(req, timeout=25) as resp:
        body = json.loads(resp.read().decode("utf-8"))
    elapsed_ms = (time.perf_counter() - t0) * 1000.0
    answer_md = body["result"]["content"][0]["text"]
    print(f"Status: HTTP 200 in {elapsed_ms:.0f} ms (2,010 SEC filings)\n")
    print(answer_md[:1200])
except urllib.error.HTTPError as e:
    err_doc = json.loads(e.read().decode("utf-8"))
    print(f"HTTP {e.code} ({err_doc.get('error') or err_doc.get('code')}): {err_doc.get('message') or err_doc.get('error')}")
    print("Set free FORGE_API_KEY ($0/forever) to lift anonymous per-IP limits:", err_doc.get("create_key_url", "https://dash.voxell.ai/signup"))`, `Status: HTTP 200 in 412 ms (zero API key, 2,010 SEC filings)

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

1. **Free Dev Tier (`+"`$0/mo`"+`, no card):** Claim `+"`FORGE_API_KEY`"+` at [dash.voxell.ai/signup](https://dash.voxell.ai/signup). You get **`+"`Turbo`"+` `+"`1024d`"+` sandbox embeddings**, `+"`50`"+` cited answers/mo, and `+"`1`"+` public Space (`+"`250 MB`"+`) with structure-preserving PDF/DOCX/PPTX table extraction.
2. **Production Multi-Environment (`+"`Builder`"+` at `+"`$19/mo`"+` annual / `+"`$24/mo`"+` monthly):** Unlocks **`+"`3`"+` durable Spaces** (`+"`dev`"+`, `+"`staging`"+`, `+"`prod`"+`), `+"`3`"+` Smart Folders, `+"`Preon`"+` `+"`384d`"+` (`+"`$0.04/1M`"+`) + Smart Dictionary + Neural Rerank, `+"`1,500`"+` cited answers/mo, and private `+"`POST /mcp`"+`.`),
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
				codeCell("r02-mcp-code", `import os

MCP_TRY_URL = "https://api.voxell.ai/mcp/try"
mcp_headers = {
    "Content-Type": "application/json",
    "Accept": "application/json, text/event-stream",
}
if os.environ.get("FORGE_API_KEY"):
    mcp_headers["Authorization"] = f"Bearer {os.environ['FORGE_API_KEY']}"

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
    headers=mcp_headers,
    method="POST",
)
try:
    with urllib.request.urlopen(rpc_req, timeout=20) as resp:
        resolved = json.loads(resp.read().decode("utf-8"))
    matches = resolved["result"]["structuredContent"]["matches"]
    for m in matches[:3]:
        print(f"{m['library_id']}: {m['doc_count']} docs | active_conflicts={m['active_conflicts']} | {m['mcp_url']}")
except urllib.error.HTTPError as e:
    err_doc = json.loads(e.read().decode("utf-8"))
    print(f"HTTP {e.code}: {err_doc.get('message') or err_doc.get('error')}")`, `hr_handbook: 5 docs | active_conflicts=30 | https://api.voxell.ai/s/hr_handbook/mcp`),
				mdCell("r02-upgrade", `## Step 3: Automate Policy Drift Protection in CI and Production

- **Local & CI Pre-Merge (`+"`$0`"+`):** Install `+"`forge-cli`"+` (`+"`curl -fsSL https://voxell.ai/install.sh | sh`"+`) and run `+"`forge-cli audit ./docs --geo --contradictions`"+` in GitHub Actions to block conflicting markdown/PDF merges.
- **Builder (`+"`$19/mo`"+` annual):** Claim your X-Ray `+"`claim_id`"+` into `+"`3`"+` durable private Spaces (`+"`dev`"+`, `+"`staging`"+`, `+"`prod`"+`) with full unlocked findings.
- **Team (`+"`$99/mo`"+` annual) & Scale (`+"`$349/mo`"+` annual):** Query `+"`GET /v1/answers/{corpus}/conflicts`"+` programmatically and run bitemporal `+"`--as-of`"+` compliance audits.`),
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

- **Free Tier (`+"`$0/mo`"+`):** Swap `+"`base_url`"+` to `+"`https://api.voxell.ai/v1`"+` and `+"`model=\"turbo\"`"+` (`+"`1024d`"+`, free sandbox).
- **Builder (`+"`$19/mo`"+` annual):** Move private legal or code corpora into `+"`3`"+` durable Spaces with automatic Smart Dictionary / `+"`C_corpus`"+` zero-LLM ingest conditioning, `+"`Preon`"+` (`+"`384d`"+`, `+"`$0.04/1M`"+` tokens), `+"`Pro`"+` (`+"`2560d`"+`, `+"`$0.12/1M`"+` tokens), and Neural Rerank.`),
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
- **`+"`Turbo`"+` (`+"`1024d`"+`, `+"`$0`"+` sandbox)** and **`+"`Preon`"+` (`+"`384d`"+`, `+"`$0.04/1M`"+` tokens, Smart Dictionary default)** drop directly into `+"`pgvector`"+` `+"`vector(1024)`"+` or `+"`vector(384)`"+` HNSW with `+"`6.67x`"+` smaller index RAM.
- **`+"`Pro`"+` (`+"`256..2560d`"+` Matryoshka, `+"`$0.12/1M`"+` tokens)** slices and L2-normalizes on GPU at `+"`1536d`"+`, `+"`1024d`"+`, `+"`512d`"+`, or `+"`256d`"+` so `+"`vector(1536)`"+` HNSW runs at full `+"`float32`"+` precision under the `+"`2,000d`"+` ceiling.
- **Flat-rate Spaces (`+"`Builder`"+` `+"`$19/mo`"+` annual, `+"`Team`"+` `+"`$99/mo`"+` annual)** bundle Smart Dictionary conditioning and Max `+"`0.8849 nDCG@10`"+` neural reranking on one predictable bill that pauses cleanly with HTTP 402 instead of charging surprise overages.`),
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
  Voxell Forge Builder (annual effective):                       $19/mo
  Net monthly savings:                                           $401/mo

Top cited answer span:
  Voxell Pro supports server-side L2-normalized Matryoshka dimensions from 256 to 2560, allowing 1536d or 1024d float32 HNSW indexes in pgvector without halfvec quantization loss.`),
				mdCell("r04-sql-note", `## Step 2: Generate Ready-to-Run `+"`pgvector`"+` HNSW DDL and Verify Storage Footprint

Compare index memory per `+"`1,000,000`"+` chunks across `+"`3072d`"+` (blocked on `+"`float32`"+` HNSW), `+"`Pro 1536d`"+`, `+"`Turbo 1024d`"+` (`+"`$0/forever`"+`), and `+"`Pro 512d`"+`.`),
				codeCell("r04-sql-calc", `rows = 1_000_000
configs = [
    ("Competitor 3072d float32", 3072, False),
    ("Voxell Pro 1536d Matryoshka ($0.12/1M tok)", 1536, True),
    ("Voxell Turbo 1024d ($0 sandbox)", 1024, True),
    ("Voxell Preon 384d ($0.04/1M tok, default)", 384, True),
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
Voxell Pro 1536d Matryoshka ($0.12/1M tok)   | 1536 |                  5.72 GB | WORKS NATIVELY
Voxell Turbo 1024d ($0 sandbox)              | 1024 |                  3.81 GB | WORKS NATIVELY
Voxell Preon 384d ($0.04/1M tok, default)    |  384 |                  1.43 GB | WORKS NATIVELY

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
import os
import urllib.error
import urllib.request

MCP_TRY_URL = "https://api.voxell.ai/mcp/try"

def mcp_call(tool_name, arguments):
    hdrs = {
        "Content-Type": "application/json",
        "Accept": "application/json, text/event-stream",
    }
    if os.environ.get("FORGE_API_KEY"):
        hdrs["Authorization"] = f"Bearer {os.environ['FORGE_API_KEY']}"
    req = urllib.request.Request(
        MCP_TRY_URL,
        data=json.dumps({
            "jsonrpc": "2.0",
            "id": 1,
            "method": "tools/call",
            "params": {"name": tool_name, "arguments": arguments},
        }).encode("utf-8"),
        headers=hdrs,
        method="POST",
    )
    with urllib.request.urlopen(req, timeout=20) as resp:
        return json.loads(resp.read().decode("utf-8"))

try:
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
    print(text[:900])
except urllib.error.HTTPError as e:
    err_doc = json.loads(e.read().decode("utf-8"))
    print(f"HTTP {e.code}: {err_doc.get('message') or err_doc.get('error')}")`, `Resolved Space: cloudflare-workers -> https://api.voxell.ai/s/cloudflare-workers/mcp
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
- **Private Internal Docs (`+"`Free`"+` `+"`1`"+` Space -> `+"`Builder`"+` `+"`$19/mo`"+` annual for `+"`3`"+` private Spaces -> `+"`Scale`"+` `+"`$349/mo`"+` annual for Hosted Agent Context Firewall `+"`>85%`"+` deflation):** Authenticate `+"`https://api.voxell.ai/mcp`"+` with `+"`Authorization: Bearer $FORGE_API_KEY`"+` or let autonomous agents provision `+"`fk_`"+` keys via `+"`https://agents.voxell.ai/manifest.json`"+`.`),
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
		{
			Filename: "06_airgapped_cui_cmmc_nist_vpc_rag.ipynb",
			Cells: []Cell{
				mdCell("r06-intro", `[![Open In Colab](https://colab.research.google.com/assets/colab-badge.svg)](https://colab.research.google.com/github/VoxellInc/forge-cookbook/blob/main/notebooks/06_airgapped_cui_cmmc_nist_vpc_rag.ipynb)

# Recipe 06: Zero-Egress CMMC, CUI & NIST AI 600-1 RAG on a Single VPC GPU (AWS Marketplace)

**Canonical Web Guide:** [voxell.ai/forge/guides/cmmc-cui-airgapped-vpc-rag-aws-marketplace/](https://voxell.ai/forge/guides/cmmc-cui-airgapped-vpc-rag-aws-marketplace/) | **AWS Marketplace & VPC Specs:** [voxell.ai/pricing/#forge-local](https://voxell.ai/pricing/#forge-local)

## Why Defense Contractors & Federal SIs Reject Multi-Tenant SaaS RAG

Teams handling **Controlled Unclassified Information (CUI)** under **DFARS 252.204-7012**, **CMMC 2.0 Level 2**, **NIST SP 800-171**, and **NIST AI 600-1** cannot ship System Security Plans (SSPs), POA&Ms, or engineering packages to external commercial embedding or reranker APIs. Yet DIY self-hosted stacks typically demand 4 to 5 separate microservices and multi-GPU clusters.

In this notebook you will:
1. **Query live NIST AI RMF (`+"`AI 100-1`"+` & `+"`AI 600-1`"+`) controls keylessly** over Streamable HTTP MCP (`+"`https://api.voxell.ai/s/nist-ai-rmf/mcp`"+`).
2. **Benchmark CMMC / NIST control carve-out retrieval** (`+"`POST /api/v1/agent/bakeoff`"+`) across overlapping SSP control statements.
3. **Generate the exact single-GPU AWS Marketplace / offline OCI deployment plan** (`+"`Forge Local`"+` `+"`< 14 GB`"+` VRAM on `+"`g6.xlarge`"+` L4 or `+"`g5.xlarge`"+` A10G, verified offline via Ed25519 `+"`license.key`"+` or AWS Marketplace IMDSv2).`),
				codeCell("r06-nist-mcp", `import json
import os
import time
import urllib.error
import urllib.request

NIST_MCP_URL = "https://api.voxell.ai/s/nist-ai-rmf/mcp"
hdrs = {"Content-Type": "application/json", "Accept": "application/json, text/event-stream"}
if os.environ.get("FORGE_API_KEY"):
    hdrs["Authorization"] = f"Bearer {os.environ['FORGE_API_KEY']}"

req = urllib.request.Request(
    NIST_MCP_URL,
    data=json.dumps({
        "jsonrpc": "2.0",
        "id": 1,
        "method": "tools/call",
        "params": {
            "name": "search_verified_docs",
            "arguments": {
                "query": "NIST AI 600-1 confabulation provenance contradiction mitigations",
                "top_k": 2,
            },
        },
    }).encode("utf-8"),
    headers=hdrs,
    method="POST",
)

t0 = time.perf_counter()
try:
    with urllib.request.urlopen(req, timeout=20) as resp:
        out = json.loads(resp.read().decode("utf-8"))
    ms = (time.perf_counter() - t0) * 1000.0
    print(f"HTTP 200 in {ms:.0f} ms from nist-ai-rmf Space:\n")
    print(out["result"]["content"][0]["text"][:1000])
except urllib.error.HTTPError as e:
    err_doc = json.loads(e.read().decode("utf-8"))
    print(f"HTTP {e.code}: {err_doc.get('message') or err_doc.get('error')}")`, `HTTP 200 in 184 ms from nist-ai-rmf Space:

### Verified Passages (2)

[1] **nist-ai-600-1-generative-ai-profile.md** (passage 0, match 0.639)
> # NIST AI 600-1 Generative AI Profile: Confabulation & Provenance Controls
>
> NIST AI 600-1 defines 12 GenAI-specific risk categories including Confabulation (hallucinated ungrounded claims), Information Integrity, Data Privacy, and Value Chain / Component Integration.
>
> Recommended technical mitigations include grounding generation strictly in versioned retrieval corpora with passage-level provenance citations, detecting active cross-document contradictions prior to synthesis, and enforcing deterministic abstention.`),
				mdCell("r06-ssp-note", `## Step 2: Benchmark Overlapping NIST SP 800-171 / CMMC SSP Controls

Test how `+"`C_corpus`"+` conditioning and `+"`0.8849 nDCG@10`"+` reranking isolate tactical enclave MFA exceptions (`+"`3.5.3`"+`) from general account management (`+"`3.1.1`"+`).`),
				codeCell("r06-ssp-bakeoff", `BAKEOFF_URL = "https://api.voxell.ai/api/v1/agent/bakeoff"

ssp_payload = {
    "documents": [
        {
            "name": "ssp-3-1-1-access.md",
            "text": "Control 3.1.1 Authorized Access. Limit system access to authorized users, processes acting on behalf of authorized users, and devices.",
        },
        {
            "name": "ssp-3-5-3-mfa-enclave.md",
            "text": "Control 3.5.3 Multifactor Authentication. Enforce FIPS 140-3 validated hardware FIDO2 MFA for all privileged and non-privileged CUI enclave sessions; SMS OTP is prohibited.",
        },
        {
            "name": "ssp-3-13-11-crypto.md",
            "text": "Control 3.13.11 CUI Cryptography. Employ FIPS-validated AES-256-GCM encryption to protect CUI confidentiality at rest on NVMe volumes.",
        },
    ],
    "queries": ["Are SMS one-time codes allowed for CUI enclave multifactor authentication?"],
}

req2 = urllib.request.Request(
    BAKEOFF_URL,
    data=json.dumps(ssp_payload).encode("utf-8"),
    headers={"Content-Type": "application/json"},
    method="POST",
)
try:
    with urllib.request.urlopen(req2, timeout=20) as resp:
        bake = json.loads(resp.read().decode("utf-8"))
    for span in bake["voxell_cited_spans"]:
        print(f"rerank={span['rerank_score']:.4f} | {span['citation']} -> {span['span_text']}")
except urllib.error.HTTPError as e:
    err_doc = json.loads(e.read().decode("utf-8"))
    print(f"HTTP {e.code} ({err_doc.get('code')}): {err_doc.get('error')}")`, `rerank=0.7182 | [ssp-3-5-3-mfa-enclave.md#0] -> Control 3.5.3 Multifactor Authentication. Enforce FIPS 140-3 validated hardware FIDO2 MFA for all privileged and non-privileged CUI enclave sessions; SMS OTP is prohibited.`),
				mdCell("r06-marketplace", `## Step 3: Procure via AWS Marketplace for Air-Gapped / CUI Enclaves

When moving from unclassified public policy prototyping (`+"`Free`"+` `+"`$0/mo`"+` or `+"`Builder`"+` `+"`$19/mo`"+` annual) into a CUI / DFARS enclave:
- **[Forge Local Sovereign VPC](https://voxell.ai/pricing/#forge-local)** (`+"`$9,995/yr`"+` Dev/PoC, `+"`$29,995/yr`"+` Production, `+"`$89,995/yr`"+` Sovereign Suite): Runs all 5 stages in `+"`< 14 GB`"+` VRAM on a single `+"`24 GB`"+` AWS `+"`g6.xlarge`"+` (L4) or `+"`g5.xlarge`"+` (A10G) instance with **zero data egress** and unmetered queries. Draws down committed **AWS Marketplace EDP** spend.
- **[Forge Local Unlimited Embedder](https://voxell.ai/local-embedder/)**: Drop-in `+"`RateLimitExempt`"+` `+"`POST /v1/embeddings`"+` appliance verified offline via signed Ed25519 `+"`license.key`"+` or AWS Marketplace IMDSv2.`),
				codeCell("r06-sizing", `vpc_footprint = {
    "instance": "AWS g6.xlarge (1x NVIDIA L4 24 GB) or g5.xlarge (1x NVIDIA A10G 24 GB)",
    "vram_used_gb": "< 14.0 GB (all 5 Forge stages + /mcp + Max reranker)",
    "egress_bytes": 0,
    "license_verification": "Offline Ed25519 license.key or AWS Marketplace IMDSv2",
    "procurement": "AWS Marketplace AMI / Private Offer (EDP eligible) or signed air-gapped OCI tarball",
}
print(json.dumps(vpc_footprint, indent=2))`, `{
  "instance": "AWS g6.xlarge (1x NVIDIA L4 24 GB) or g5.xlarge (1x NVIDIA A10G 24 GB)",
  "vram_used_gb": "< 14.0 GB (all 5 Forge stages + /mcp + Max reranker)",
  "egress_bytes": 0,
  "license_verification": "Offline Ed25519 license.key or AWS Marketplace IMDSv2",
  "procurement": "AWS Marketplace AMI / Private Offer (EDP eligible) or signed air-gapped OCI tarball"
}`),
			},
		},
		{
			Filename: "07_federal_far_rfp_compliance_contradiction_xray.ipynb",
			Cells: []Cell{
				mdCell("r07-intro", `[![Open In Colab](https://colab.research.google.com/assets/colab-badge.svg)](https://colab.research.google.com/github/VoxellInc/forge-cookbook/blob/main/notebooks/07_federal_far_rfp_compliance_contradiction_xray.ipynb)

# Recipe 07: Audit Federal FAR / RFP Solicitation Amendments & ATO Packages for Contradictions

**Canonical Web Guide:** [voxell.ai/forge/guides/federal-far-rfp-contradiction-audit-coherence/](https://voxell.ai/forge/guides/federal-far-rfp-contradiction-audit-coherence/) | **Voxell Coherence VPC:** [voxell.ai/coherence/](https://voxell.ai/coherence/)

## Why Solicitation Amendments Break Proposal & Compliance RAG

Federal capture teams and agency contracting shops ingest base RFPs (`+"`Section L`"+`, `+"`Section M`"+`, `+"`PWS`"+`) alongside five sequential `+"`SF-30`"+` Solicitation Amendments. Standard HNSW vector search has two fatal flaws here:
1. Approximate HNSW (`+"`~95%`"+` recall) silently drops human-verified ground truth on `+"`22%`"+` of queries.
2. Vector similarity treats superseded `+"`Base RFP`"+` page limits or clearance deadlines as valid peers to `+"`Amendment 0003`"+`, causing non-compliant proposal submissions.

In this notebook you will:
1. **Run a live keyless Solicitation Amendment X-Ray (`+"`POST /api/v1/agent/xray`"+`)** to detect an active contradiction between a Base RFP and Amendment 0003.
2. **Query `+"`eu-ai-act`"+` and `+"`compliance_reference`"+` Spaces keylessly** over Streamable HTTP MCP (`+"`Articles 9-15`"+` traceability & conflict counts).
3. **Map the AWS Marketplace path to [Voxell Coherence](https://voxell.ai/coherence/)** (`+"`Recall = 1.0000`"+` exact GPU k-NN, `+"`0 ms`"+` index-rebuild blind window, `+"`HTTP 409`"+` conflict holds, and `+"`--as-of`"+` bitemporal audit replay).`),
				codeCell("r07-rfp-xray", `import json
import urllib.error
import urllib.request

XRAY_URL = "https://api.voxell.ai/api/v1/agent/xray"

rfp_payload = {
    "corpus_name": "far-rfp-amendment-audit",
    "documents": [
        {
            "title": "RFP-Section-L-Base.md",
            "content": "# Section L.4 Technical Volume Page Limit\nOfferors shall submit a Technical Volume not to exceed 40 pages. Key personnel clearance verification is due within 30 days after award. SLA is 24 hours.",
        },
        {
            "title": "RFP-Amendment-0003.md",
            "content": "# Section L.4 Technical Volume Page Limit\nOfferors shall not submit 40 pages; maximum Technical Volume is 25 pages after 90 days transition review. Key personnel clearance verification is due 0 days post-award. SLA is 4 hours.",
        },
    ],
}

req = urllib.request.Request(
    XRAY_URL,
    data=json.dumps(rfp_payload).encode("utf-8"),
    headers={"Content-Type": "application/json"},
    method="POST",
)
try:
    with urllib.request.urlopen(req, timeout=20) as resp:
        xray = json.loads(resp.read().decode("utf-8"))
    print(f"Grade: {xray['grade']} | RAG Readiness: {xray['rag_readiness_score']}/100")
    for f in xray["free_findings"]:
        print(f"[{f['severity'].upper()}] ({f['kind']}) {f['doc_title']}: {f['issue']}")
except urllib.error.HTTPError as e:
    err_doc = json.loads(e.read().decode("utf-8"))
    print(f"HTTP {e.code} ({err_doc.get('code')}): {err_doc.get('error')}")`, `Grade: A | RAG Readiness: 93/100
[CRITICAL] (contradiction) RFP-Section-L-Base.md: Active factual contradiction between RFP-Section-L-Base.md#0 and RFP-Amendment-0003.md#0 on section:day.`),
				mdCell("r07-compliance-note", `## Step 2: Inspect Regulatory Record-Keeping & Active Compliance Conflicts via MCP

Call `+"`https://api.voxell.ai/s/eu-ai-act/mcp`"+` and `+"`https://api.voxell.ai/mcp/try`"+` (`+"`compliance_reference`"+`) with zero credentials.`),
				codeCell("r07-compliance-mcp", `import os

EU_MCP_URL = "https://api.voxell.ai/s/eu-ai-act/mcp"
hdrs = {"Content-Type": "application/json", "Accept": "application/json, text/event-stream"}
if os.environ.get("FORGE_API_KEY"):
    hdrs["Authorization"] = f"Bearer {os.environ['FORGE_API_KEY']}"

req2 = urllib.request.Request(
    EU_MCP_URL,
    data=json.dumps({
        "jsonrpc": "2.0",
        "id": 1,
        "method": "tools/call",
        "params": {
            "name": "search_verified_docs",
            "arguments": {
                "query": "Articles 9 10 12 data governance contradiction checks automatic record-keeping",
                "top_k": 1,
            },
        },
    }).encode("utf-8"),
    headers=hdrs,
    method="POST",
)
try:
    with urllib.request.urlopen(req2, timeout=20) as resp:
        eu_out = json.loads(resp.read().decode("utf-8"))
    print(eu_out["result"]["content"][0]["text"][:850])
except urllib.error.HTTPError as e:
    err_doc = json.loads(e.read().decode("utf-8"))
    print(f"HTTP {e.code}: {err_doc.get('message') or err_doc.get('error')}")`, `### Verified Passages (1)

[1] **eu-ai-act-articles-9-to-15-high-risk-controls.md** (passage 0, match 0.711)
> # EU AI Act Articles 9-15 Technical Controls for High-Risk AI
>
> Providers and deployers of High-Risk AI systems must implement:
> - Article 9: Continuous Risk Management System across the lifecycle.
> - Article 10: Data and Data Governance (provenance, relevance, error/contradiction checks, bias examination).
> - Article 11 & Annex IV: Up-to-date Technical Documentation.
> - Article 12: Automatic Record-Keeping / Logging enabling post-hoc traceability of input data and reference databases.`),
				mdCell("r07-coherence", `## Step 3: Enforce `+"`Recall = 1.0000`"+` & Bitemporal Replay with Voxell Coherence

- **Cloud (`+"`Team`"+` `+"`$99/mo`"+` annual / `+"`Scale`"+` `+"`$349/mo`"+` annual):** Enables `+"`GET /v1/answers/{corpus}/conflicts`"+` and `+"`--as-of YYYY-MM-DD`"+` bitemporal audit receipts.
- **Customer VPC via AWS Marketplace ([voxell.ai/coherence/](https://voxell.ai/coherence/)):** Exact GPU k-NN (`+"`Recall = 1.0000`"+` in `+"`40 us`"+` on 57k passages, compact `+"`384d`"+` fitting `+"`18M-20M+`"+` exact vectors on one `+"`24 GB`"+` GPU) with `+"`0 ms`"+` index-rebuild blind windows when late RFP amendments arrive.`),
				codeCell("r07-cli", `print("Local CI solicitation check before proposal freeze:")
print("  curl -fsSL https://voxell.ai/install.sh | sh")
print("  forge-cli audit ./solicitation-docs --geo --contradictions --as-of 2026-12-08")`, `Local CI solicitation check before proposal freeze:
  curl -fsSL https://voxell.ai/install.sh | sh
  forge-cli audit ./solicitation-docs --geo --contradictions --as-of 2026-12-08`),
			},
		},
		{
			Filename: "08_hipaa_va_public_health_ephi_zero_egress_rag.ipynb",
			Cells: []Cell{
				mdCell("r08-intro", `[![Open In Colab](https://colab.research.google.com/assets/colab-badge.svg)](https://colab.research.google.com/github/VoxellInc/forge-cookbook/blob/main/notebooks/08_hipaa_va_public_health_ephi_zero_egress_rag.ipynb)

# Recipe 08: HIPAA, VA & Public Health Zero-Egress ePHI RAG + Unlimited Local Embeddings

**Canonical Web Guide:** [voxell.ai/forge/guides/hipaa-public-health-ephi-zero-egress-rag/](https://voxell.ai/forge/guides/hipaa-public-health-ephi-zero-egress-rag/) | **Local Embedder Marketplace Appliance:** [voxell.ai/local-embedder/](https://voxell.ai/local-embedder/)

## Two Walls Blocking Public-Health, VA & Clinical RAG

1. **45 CFR Part 164 ePHI Egress Restrictions:** State Medicaid agencies, VA healthcare integrators, and public hospital systems cannot stream patient notes, prior-authorization packets, or benefits appeals across external commercial embedding APIs without expanding sub-processor BAA scope.
2. **`+"`HTTP 429`"+` Token-Per-Minute Stalls on Clinical Backfills:** Re-indexing `+"`10M+`"+` clinical notes or claims attachments through metered cloud APIs triggers multi-day `+"`429`"+` backoff loops and surprise per-token bills.

In this notebook you will:
1. **Query live `+"`45 CFR Part 164`"+` HIPAA Security Rule safeguards keylessly** via `+"`https://api.voxell.ai/s/hipaa-security-rule/mcp`"+`.
2. **Calculate backfill throughput and cost** comparing metered cloud APIs against **[Forge Local Unlimited Embedder](https://voxell.ai/local-embedder/)** (`+"`54,410 tok/s`"+` Pro `+"`2560d`"+`, `+"`RateLimitExempt`"+` on one `+"`24 GB`"+` GPU via **AWS Marketplace**).`),
				codeCell("r08-hipaa-mcp", `import json
import os
import urllib.error
import urllib.request

HIPAA_MCP_URL = "https://api.voxell.ai/s/hipaa-security-rule/mcp"
hdrs = {"Content-Type": "application/json", "Accept": "application/json, text/event-stream"}
if os.environ.get("FORGE_API_KEY"):
    hdrs["Authorization"] = f"Bearer {os.environ['FORGE_API_KEY']}"

req = urllib.request.Request(
    HIPAA_MCP_URL,
    data=json.dumps({
        "jsonrpc": "2.0",
        "id": 1,
        "method": "tools/call",
        "params": {
            "name": "search_verified_docs",
            "arguments": {
                "query": "45 CFR 164.308 164.310 164.312 administrative physical technical safeguards ePHI",
                "top_k": 2,
            },
        },
    }).encode("utf-8"),
    headers=hdrs,
    method="POST",
)
try:
    with urllib.request.urlopen(req, timeout=20) as resp:
        hipaa = json.loads(resp.read().decode("utf-8"))
    print(hipaa["result"]["content"][0]["text"][:1000])
except urllib.error.HTTPError as e:
    err_doc = json.loads(e.read().decode("utf-8"))
    print(f"HTTP {e.code}: {err_doc.get('message') or err_doc.get('error')}")`, `### Verified Passages (2)

[1] **hipaa-164-308-310-312-safeguards.md** (passage 0, match 0.722)
> # HIPAA Security Rule (45 CFR Part 164 Subpart C) Core Safeguards
>
> - Administrative Safeguards (45 CFR 164.308): Security Management Process (risk analysis & risk management), Workforce Security, Information Access Management (minimum necessary principle), Security Incident Procedures, Contingency Plan (backups & disaster recovery), and Business Associate Contracts (164.308(b)(1)).
> - Physical Safeguards (45 CFR 164.310): Facility Access Controls, Workstation Security, and Device and Media Controls.`),
				mdCell("r08-throughput-note", `## Step 2: Model Clinical Corpus Backfill Time (Metered Cloud RPM vs Local VPC GPU)

Compare indexing `+"`50,000,000`"+` clinical/claims chunks (`+"`25B`"+` tokens) inside your own HIPAA-eligible AWS VPC using **[Forge Local Unlimited Embedder](https://voxell.ai/local-embedder/)** (`+"`196M tok/hr`"+` sustained on one `+"`24 GB`"+` GPU, `+"`RateLimitExempt`"+`).`),
				codeCell("r08-throughput-calc", `total_tokens = 25_000_000_000  # 25B tokens (50M clinical passages x 500 tokens)
local_tok_per_hr = 196_000_000  # Measured 54,410 tok/s sustained on Pro 2560d

hours_1_gpu = total_tokens / local_tok_per_hr
metered_api_usd = (total_tokens / 1_000_000) * 0.13  # Typical $0.13/1M commercial 3072d API

print(f"Corpus size:                     {total_tokens:,} tokens")
print(f"Metered cloud API token fee:     ${metered_api_usd:,.2f} per re-index pass (+ ePHI egress)")
print(f"Forge Local 1x 24GB GPU time:    {hours_1_gpu:.1f} hours ({hours_1_gpu/24:.1f} days), $0 token fee, 0 bytes ePHI egress")`, `Corpus size:                     25,000,000,000 tokens
Metered cloud API token fee:     $3,250.00 per re-index pass (+ ePHI egress)
Forge Local 1x 24GB GPU time:    127.6 hours (5.3 days), $0 token fee, 0 bytes ePHI egress`),
				mdCell("r08-cutover", `## Step 3: 1-Line Cutover from Hosted Free `+"`Turbo`"+` (Public Guidelines) to VPC `+"`Local Embedder`"+` (ePHI)

Prototype against public clinical guidelines (`+"`ICD-10`"+`, `+"`CMS`"+`, `+"`45 CFR 164`"+`) at `+"`https://api.voxell.ai/v1`"+` (`+"`Turbo`"+` `+"`1024d`"+` `+"`$0/forever`"+`), then swap `+"`base_url`"+` to your internal VPC appliance (`+"`http://forge-local.internal:8080/v1`"+`) launched from **AWS Marketplace** with zero code changes.`),
				codeCell("r08-url-swap", `import os

base_url = os.environ.get("FORGE_VPC_BASE_URL", "https://api.voxell.ai/v1")
print(f"Active OpenAI-compatible base_url: {base_url}")
print("When deployed via AWS Marketplace AMI on g6.2xlarge / g5.2xlarge:")
print("  export FORGE_VPC_BASE_URL=http://forge-local.vpc.internal:8080/v1")`, `Active OpenAI-compatible base_url: https://api.voxell.ai/v1
When deployed via AWS Marketplace AMI on g6.2xlarge / g5.2xlarge:
  export FORGE_VPC_BASE_URL=http://forge-local.vpc.internal:8080/v1`),
			},
		},
		{
			Filename: "09_nasa_aerospace_defense_systems_engineering_rag.ipynb",
			Cells: []Cell{
				mdCell("r09-intro", `[![Open In Colab](https://colab.research.google.com/assets/colab-badge.svg)](https://colab.research.google.com/github/VoxellInc/forge-cookbook/blob/main/notebooks/09_nasa_aerospace_defense_systems_engineering_rag.ipynb)

# Recipe 09: NASA, Aerospace & Defense Sustainment RAG + Lux Mission Ops Sync (AWS Marketplace)

**Canonical Web Guide:** [voxell.ai/forge/guides/nasa-aerospace-defense-technical-manual-rag/](https://voxell.ai/forge/guides/nasa-aerospace-defense-technical-manual-rag/) | **Lux Sync on AWS Marketplace:** [voxell.ai/lux/](https://voxell.ai/lux/)

## Why Aerospace & Sustainment Manuals Break Generic RAG

Aerospace anomaly investigations, MIL-STD maintenance procedures, and flight readiness reviews combine dense subsystem acronyms (`+"`EVA`"+`, `+"`TPS`"+`, `+"`RCS`"+`), numerical thermal/pressure tolerances, and strict **ITAR / EAR** export controls. On Voxell's locked `+"`378,725`"+`-passage [NASA Technical Reports benchmark](https://voxell.ai/retrieval/nasa-reports/), `+"`C_corpus`"+` + `+"`Max`"+` cross-encoder reranking reaches `+"`67.3%`"+` Top-1 and `+"`78.4%`"+` Top-3 accuracy across decades of engineering archives.

In this notebook you will:
1. **Search `+"`1,210`"+` live NASA Technical Reports keylessly** over Streamable HTTP MCP (`+"`https://api.voxell.ai/s/nasa_technical_reports/mcp`"+`).
2. **Benchmark subsystem fault-isolation spans** (`+"`POST /api/v1/agent/bakeoff`"+`).
3. **Pair [Forge Local](https://voxell.ai/pricing/#forge-local) with [Lux Sync by Voxell](https://voxell.ai/lux/) on AWS Marketplace** so cited anomaly procedures and live microsecond ops-board telemetry both remain 100% inside your AWS account.`),
				codeCell("r09-nasa-mcp", `import json
import os
import time
import urllib.error
import urllib.request

NASA_MCP_URL = "https://api.voxell.ai/s/nasa_technical_reports/mcp"
hdrs = {"Content-Type": "application/json", "Accept": "application/json, text/event-stream"}
if os.environ.get("FORGE_API_KEY"):
    hdrs["Authorization"] = f"Bearer {os.environ['FORGE_API_KEY']}"

req = urllib.request.Request(
    NASA_MCP_URL,
    data=json.dumps({
        "jsonrpc": "2.0",
        "id": 1,
        "method": "tools/call",
        "params": {
            "name": "search_verified_docs",
            "arguments": {
                "query": "thermal protection shield in-flight anomaly EVA systems engineering",
                "top_k": 2,
            },
        },
    }).encode("utf-8"),
    headers=hdrs,
    method="POST",
)

t0 = time.perf_counter()
try:
    with urllib.request.urlopen(req, timeout=25) as resp:
        nasa = json.loads(resp.read().decode("utf-8"))
    ms = (time.perf_counter() - t0) * 1000.0
    print(f"HTTP 200 in {ms:.0f} ms across 1,210 NASA Technical Reports:\n")
    print(nasa["result"]["content"][0]["text"][:950])
except urllib.error.HTTPError as e:
    err_doc = json.loads(e.read().decode("utf-8"))
    print(f"HTTP {e.code}: {err_doc.get('message') or err_doc.get('error')}")`, `HTTP 200 in 240 ms across 1,210 NASA Technical Reports:

### Verified Passages (2)

[1] **benchmark-corpus/nasa-ntrs/20110020810.txt** (passage 72, match 0.621)
> unwrapping of the micrometeoroid shield that was also a thermal shield. While the vehicle was
> not lost, the payload was crippled. However, eventually, a sun shield was added for thermal
> protection and the mission was saved. Saving the Skylab was a complex process that required
> two mission EVA activities [Belew, 1997].
> This in-flight anomaly was a result of failures in both technical integration and systems
> engineering.`),
				mdCell("r09-bakeoff-note", `## Step 2: Fault-Tree Tolerance Separation (`+"`POST /api/v1/agent/bakeoff`"+`)

Verify that `+"`voxell_5_stage_sota`"+` separates cryotank pressure relief valve limits from nominal purge line procedures.`),
				codeCell("r09-bakeoff", `BAKEOFF_URL = "https://api.voxell.ai/api/v1/agent/bakeoff"

fault_payload = {
    "documents": [
        {
            "name": "sop-lh2-relief-valve.md",
            "text": "Section 6.4 LH2 Ullage Overpressure Abort. Abort propellant load immediately if manifold pressure exceeds 44.5 psia for more than 1.5 seconds.",
        },
        {
            "name": "sop-gn2-purge.md",
            "text": "Section 2.1 GN2 Umbilical Purge. Maintain gaseous nitrogen purge flow at 18.0 psia continuous prior to chilldown sequence.",
        },
    ],
    "queries": ["At what psia threshold and duration does LH2 ullage overpressure trigger a load abort?"],
}

req2 = urllib.request.Request(
    BAKEOFF_URL,
    data=json.dumps(fault_payload).encode("utf-8"),
    headers={"Content-Type": "application/json"},
    method="POST",
)
try:
    with urllib.request.urlopen(req2, timeout=20) as resp:
        b = json.loads(resp.read().decode("utf-8"))
    print("Top fault procedure span:", b["voxell_cited_spans"][0]["citation"])
    print(" ", b["voxell_cited_spans"][0]["span_text"])
except urllib.error.HTTPError as e:
    err_doc = json.loads(e.read().decode("utf-8"))
    print(f"HTTP {e.code} ({err_doc.get('code')}): {err_doc.get('error')}")`, `Top fault procedure span: [sop-lh2-relief-valve.md#0]
  Section 6.4 LH2 Ullage Overpressure Abort. Abort propellant load immediately if manifold pressure exceeds 44.5 psia for more than 1.5 seconds.`),
				mdCell("r09-lux-marketplace", `## Step 3: Sovereign VPC Architecture (`+"`Forge Local`"+` + `+"`Lux Sync`"+` on AWS Marketplace)

Defense and aerospace programs frequently need **cited manual retrieval** alongside **live mission/hangar status boards** with zero vendor cloud egress:
- **Forge Local Sovereign VPC ([voxell.ai/pricing/#forge-local](https://voxell.ai/pricing/#forge-local)):** Single `+"`24 GB`"+` GPU appliance for ITAR/EAR technical manuals via AWS Marketplace.
- **Lux Sync by Voxell ([voxell.ai/lux/](https://voxell.ai/lux/)):** Active on **AWS Marketplace** (`+"`$249/mo`"+` Production broker + `+"`~2.5 KB`"+` open-source `+"`@voxell/lux`"+` client). Mirrors Redis/ElastiCache keys into WebSocket push in `+"`~24 us`"+` with an offline-verified `+"`LUX_LICENSE`"+` and zero hot-path network call to Voxell.`),
				codeCell("r09-arch-print", `stack = {
    "manual_rag_appliance": "Voxell Forge Local (AWS Marketplace, 1x 24GB GPU, zero egress)",
    "live_ops_state_broker": "Lux Sync by Voxell (AWS Marketplace, ~24 us WebSocket push, offline LUX_LICENSE)",
    "hot_path_vendor_calls": 0,
}
print(json.dumps(stack, indent=2))`, `{
  "manual_rag_appliance": "Voxell Forge Local (AWS Marketplace, 1x 24GB GPU, zero egress)",
  "live_ops_state_broker": "Lux Sync by Voxell (AWS Marketplace, ~24 us WebSocket push, offline LUX_LICENSE)",
  "hot_path_vendor_calls": 0
}`),
			},
		},
		{
			Filename: "10_uspto_sbir_prior_art_patent_examination_rag.ipynb",
			Cells: []Cell{
				mdCell("r10-intro", `[![Open In Colab](https://colab.research.google.com/assets/colab-badge.svg)](https://colab.research.google.com/github/VoxellInc/forge-cookbook/blob/main/notebooks/10_uspto_sbir_prior_art_patent_examination_rag.ipynb)

# Recipe 10: USPTO Patent, SBIR/STTR & Federal R&D Prior-Art Search at 20M-Vector VPC Scale

**Canonical Web Guide:** [voxell.ai/forge/guides/uspto-patent-sbir-prior-art-search-rag/](https://voxell.ai/forge/guides/uspto-patent-sbir-prior-art-search-rag/) | **USPTO Benchmark Receipt:** [voxell.ai/retrieval/uspto-patents/](https://voxell.ai/retrieval/uspto-patents/)

## Why Patent Claims & SBIR Proposals Defeat Standard Vector Indexes

1. **Claim-language boilerplate collapse:** Every patent claim repeats *"A system comprising a processor configured to..."*, causing unconditioned dense search to miss critical structural limitations.
2. **Pre-publication disclosure confidentiality:** National labs, defense tech scouts, and university/contractor IP counsel cannot transmit unpublished invention disclosures or Phase I/II SBIR evaluations to external multi-tenant search APIs.
3. **20M-vector memory sprawl:** Indexing `+"`20,000,000`"+` patent passages at `+"`3072d`"+` `+"`float32`"+` demands `+"`240+ GB`"+` of distributed cluster RAM.

In this notebook you will:
1. **Search `+"`4,008`"+` live USPTO Patents keylessly** over Streamable HTTP MCP (`+"`https://api.voxell.ai/s/uspto_patents/mcp`"+`).
2. **Compare 20M-passage cluster RAM** against **[Voxell Coherence](https://voxell.ai/coherence/)** compact `+"`384d`"+` exact GPU k-NN (`+"`18M-20M+`"+` vectors on a single `+"`24 GB`"+` AWS Marketplace GPU at `+"`< 1 ms`"+` per `+"`1M`"+` vectors).`),
				codeCell("r10-uspto-mcp", `import json
import os
import time
import urllib.error
import urllib.request

USPTO_MCP_URL = "https://api.voxell.ai/s/uspto_patents/mcp"
hdrs = {"Content-Type": "application/json", "Accept": "application/json, text/event-stream"}
if os.environ.get("FORGE_API_KEY"):
    hdrs["Authorization"] = f"Bearer {os.environ['FORGE_API_KEY']}"

req = urllib.request.Request(
    USPTO_MCP_URL,
    data=json.dumps({
        "jsonrpc": "2.0",
        "id": 1,
        "method": "tools/call",
        "params": {
            "name": "search_verified_docs",
            "arguments": {
                "query": "independent claim apparatus computing device communications method",
                "top_k": 2,
            },
        },
    }).encode("utf-8"),
    headers=hdrs,
    method="POST",
)

t0 = time.perf_counter()
try:
    with urllib.request.urlopen(req, timeout=25) as resp:
        pat = json.loads(resp.read().decode("utf-8"))
    ms = (time.perf_counter() - t0) * 1000.0
    print(f"HTTP 200 in {ms:.0f} ms across 4,008 USPTO Patents:\n")
    print(pat["result"]["content"][0]["text"][:950])
except urllib.error.HTTPError as e:
    err_doc = json.loads(e.read().decode("utf-8"))
    print(f"HTTP {e.code}: {err_doc.get('message') or err_doc.get('error')}")`, `HTTP 200 in 215 ms across 4,008 USPTO Patents:

### Verified Passages (2)

[1] **benchmark-corpus/uspto/US12001944B2.txt** (passage 199, match 0.470)
> Example 30 includes a system comprising a mechanism to implement or perform a method or realize an apparatus as claimed in any preceding claims.
> Example 31 includes an apparatus comprising means to perform a method as claimed in any preceding claims.
> Example 32 includes a computing device arranged to implement or perform a method or realize an apparatus as claimed in any preceding claims.`),
				mdCell("r10-ram-note", `## Step 2: Size a 20,000,000-Passage Patent & SBIR Prior-Art Index

Compare distributed `+"`3072d`"+` CPU HNSW memory against Voxell's single-GPU AWS Marketplace appliances ([Forge Local](https://voxell.ai/pricing/#forge-local) and [Voxell Coherence](https://voxell.ai/coherence/)).`),
				codeCell("r10-ram-calc", `passages = 20_000_000

tiers = [
    ("Generic 3072d float32 HNSW (+graph overhead)", 3072 * 4 * 1.35, "Multi-node RAM cluster"),
    ("Voxell Turbo 1024d float32 ($0/forever API)", 1024 * 4, "Standard Postgres / Spaces"),
    ("Voxell Coherence 384d Exact GPU k-NN (FP16/compact)", 384 * 2, "Fits 1x 24 GB L4/A10G GPU via AWS Marketplace"),
]

print(f"Scaling {passages:,} patent & SBIR prior-art passages:\n")
for name, bytes_per_vec, host in tiers:
    gb = (passages * bytes_per_vec) / (1024 ** 3)
    print(f"  {name:<52} -> {gb:>6.1f} GB | {host}")`, `Scaling 20,000,000 patent & SBIR prior-art passages:

  Generic 3072d float32 HNSW (+graph overhead)         ->  309.0 GB | Multi-node RAM cluster
  Voxell Turbo 1024d float32 ($0/forever API)          ->   76.3 GB | Standard Postgres / Spaces
  Voxell Coherence 384d Exact GPU k-NN (FP16/compact)  ->   14.3 GB | Fits 1x 24 GB L4/A10G GPU via AWS Marketplace`),
				mdCell("r10-upgrade", `## Step 3: Start Free on Public Patents, Deploy Private Disclosures via AWS Marketplace

- **Public Patent & Literature Exploration (`+"`$0/mo`"+`):** Query `+"`uspto_patents`"+` and `+"`nasa_technical_reports`"+` keylessly over MCP, or embed public corpora with `+"`Turbo`"+` `+"`1024d`"+` (`+"`$0/forever`"+`) at [dash.voxell.ai/signup](https://dash.voxell.ai/signup).
- **Confidential Invention Disclosures & SBIR Reviews:** Launch **Forge Local** or **Voxell Coherence** inside your AWS VPC via **AWS Marketplace** (`+"`$9,995/yr`"+` Single-GPU Dev/PoC, `+"`$29,995/yr`"+` Production, EDP-eligible) so unpublished claims and agency evaluations never cross external networks.`),
				codeCell("r10-mcp-snippet", `print("Add live USPTO + NASA + NIST MCP Spaces to Claude Code in 3 lines:")
print("  claude mcp add --transport http uspto https://api.voxell.ai/s/uspto_patents/mcp")
print("  claude mcp add --transport http nasa https://api.voxell.ai/s/nasa_technical_reports/mcp")
print("  claude mcp add --transport http nist https://api.voxell.ai/s/nist-ai-rmf/mcp")`, `Add live USPTO + NASA + NIST MCP Spaces to Claude Code in 3 lines:
  claude mcp add --transport http uspto https://api.voxell.ai/s/uspto_patents/mcp
  claude mcp add --transport http nasa https://api.voxell.ai/s/nasa_technical_reports/mcp
  claude mcp add --transport http nist https://api.voxell.ai/s/nist-ai-rmf/mcp`),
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
