# Voxell Forge Cookbook

[![AI Docs Truth](https://api.voxell.ai/badge/github.com/voxellinc/forge-cookbook.svg)](https://voxell.ai/audit/)
[![Go Reference](https://pkg.go.dev/badge/github.com/VoxellInc/forge-cookbook/go.svg)](https://pkg.go.dev/github.com/VoxellInc/forge-cookbook/go)
[![MCP Registry](https://img.shields.io/badge/MCP_Registry-ai.voxell%2Fforge-0d6b4a)](https://github.com/VoxellInc/forge-mcp)
[![OpenVEX Verified](https://app.vciy.com/badge/openvex.svg)](https://vciy.com/verify)
[![Live CISA KEV](https://app.vciy.com/badge/kev.svg)](https://vciy.com/kev)

Runnable Google Colab notebooks, Go verification CLIs, TypeScript examples, and Agent Skill Packs for **Voxell Forge**: structure-aware document ingest, Corpus X-Ray contradiction detection, `C_corpus` dialect-conditioned embeddings (`Turbo` 1024d free forever, `Pro` 2560d Matryoshka), Max neural cross-encoder reranking (`0.8849 nDCG@10`), and Streamable HTTP MCP.

Every notebook in this repository runs **live against `https://api.voxell.ai` in cell 1 with zero API key**. When you are ready to index your own documents or generate unlimited `Turbo` 1024d embeddings at `$0`, claim a free key and `1` free Space at [dash.voxell.ai/signup](https://dash.voxell.ai/signup) (no credit card) or provision autonomously via [agents.voxell.ai/llms.txt](https://agents.voxell.ai/llms.txt).

## 10 Pain-Driven Runnable Recipes

### Part I: Commercial RAG, Embeddings & Coding-Agent MCP (01 - 05)

| # | Production Retrieval Failure | 1-Click Runnable Colab | Web Guide | Agent Skill |
| :--- | :--- | :--- | :--- | :--- |
| **01** | **Multi-column PDF financial tables shatter in SEC 10-K / 10-Q RAG** (detached headers, scrambled YoY numbers) | [![Open In Colab](https://colab.research.google.com/assets/colab-badge.svg)](https://colab.research.google.com/github/VoxellInc/forge-cookbook/blob/main/notebooks/01_pdf_tables_sec_10k_rag.ipynb) | [SEC 10-K PDF Table Guide](https://voxell.ai/forge/guides/sec-10k-pdf-table-rag-cookbook/) | [`skills/sec-10k-table-rag`](./skills/sec-10k-table-rag/SKILL.md) |
| **02** | **Stale HR, security, and refund policies contradict newer rules** and make your RAG bot quote revoked SLAs | [![Open In Colab](https://colab.research.google.com/assets/colab-badge.svg)](https://colab.research.google.com/github/VoxellInc/forge-cookbook/blob/main/notebooks/02_contradiction_detection_policy_drift.ipynb) | [Contradiction X-Ray Guide](https://voxell.ai/forge/guides/detect-contradicting-policies-rag-xray/) | [`skills/contradiction-xray-audit`](./skills/contradiction-xray-audit/SKILL.md) |
| **03** | **Narrow-cone cosine collapse (`0.80+` similarity everywhere)** on legal contracts and Go/TypeScript monorepos | [![Open In Colab](https://colab.research.google.com/assets/colab-badge.svg)](https://colab.research.google.com/github/VoxellInc/forge-cookbook/blob/main/notebooks/03_narrow_cone_anisotropy_legal_code.ipynb) | [Fix Narrow-Cone Collapse](https://voxell.ai/forge/guides/fix-narrow-cone-cosine-collapse-contracts-code/) | [`skills/fix-narrow-cone-embeddings`](./skills/fix-narrow-cone-embeddings/SKILL.md) |
| **04** | **`pgvector` 2,000-dimension HNSW cap (`8191` bytes error) + `$1,400+/mo` external reranker tax** | [![Open In Colab](https://colab.research.google.com/assets/colab-badge.svg)](https://colab.research.google.com/github/VoxellInc/forge-cookbook/blob/main/notebooks/04_replace_rerank_tax_matryoshka_pgvector.ipynb) | [Matryoshka + pgvector Guide](https://voxell.ai/forge/guides/cut-reranker-bills-matryoshka-pgvector/) | [`skills/pgvector-matryoshka-no-rerank-tax`](./skills/pgvector-matryoshka-no-rerank-tax/SKILL.md) |
| **05** | **Coding agents burn 25,000+ prompt tokens per turn** scraping raw HTML docs in Claude Code, Codex, and Cursor | [![Open In Colab](https://colab.research.google.com/assets/colab-badge.svg)](https://colab.research.google.com/github/VoxellInc/forge-cookbook/blob/main/notebooks/05_mcp_context_firewall_coding_agents.ipynb) | [MCP Context Firewall Guide](https://voxell.ai/forge/guides/stop-mcp-context-window-burn-claude-cursor/) | [`skills/mcp-context-firewall`](./skills/mcp-context-firewall/SKILL.md) |

### Part II: Government, Public-Sector & AWS Marketplace Sovereign VPC (06 - 10)

| # | Regulated / Public-Sector Workload & AWS Marketplace Path | 1-Click Runnable Colab | Web Guide | Agent Skill |
| :--- | :--- | :--- | :--- | :--- |
| **06** | **CMMC 2.0, CUI & NIST AI 600-1 zero-egress RAG** -> **Forge Local** (`1x 24 GB` GPU via AWS Marketplace) | [![Open In Colab](https://colab.research.google.com/assets/colab-badge.svg)](https://colab.research.google.com/github/VoxellInc/forge-cookbook/blob/main/notebooks/06_airgapped_cui_cmmc_nist_vpc_rag.ipynb) | [CMMC / CUI VPC Guide](https://voxell.ai/forge/guides/cmmc-cui-airgapped-vpc-rag-aws-marketplace/) | [`skills/cmmc-cui-nist-vpc-rag`](./skills/cmmc-cui-nist-vpc-rag/SKILL.md) |
| **07** | **Federal FAR / RFP solicitation amendments & ATO conflict audit** -> **Voxell Coherence** (`Recall = 1.0000` VPC) | [![Open In Colab](https://colab.research.google.com/assets/colab-badge.svg)](https://colab.research.google.com/github/VoxellInc/forge-cookbook/blob/main/notebooks/07_federal_far_rfp_compliance_contradiction_xray.ipynb) | [FAR / RFP Coherence Guide](https://voxell.ai/forge/guides/federal-far-rfp-contradiction-audit-coherence/) | [`skills/federal-far-rfp-contradiction-xray`](./skills/federal-far-rfp-contradiction-xray/SKILL.md) |
| **08** | **HIPAA 45 CFR 164, VA & public-health zero-egress ePHI backfills** -> **Forge Local Unlimited Embedder** | [![Open In Colab](https://colab.research.google.com/assets/colab-badge.svg)](https://colab.research.google.com/github/VoxellInc/forge-cookbook/blob/main/notebooks/08_hipaa_va_public_health_ephi_zero_egress_rag.ipynb) | [HIPAA ePHI VPC Guide](https://voxell.ai/forge/guides/hipaa-public-health-ephi-zero-egress-rag/) | [`skills/hipaa-ephi-zero-egress-rag`](./skills/hipaa-ephi-zero-egress-rag/SKILL.md) |
| **09** | **NASA NTRS (`1,210` reports), aerospace & ITAR manuals + mission ops** -> **Forge Local + Lux Sync** (AWS Marketplace) | [![Open In Colab](https://colab.research.google.com/assets/colab-badge.svg)](https://colab.research.google.com/github/VoxellInc/forge-cookbook/blob/main/notebooks/09_nasa_aerospace_defense_systems_engineering_rag.ipynb) | [NASA & Aerospace Guide](https://voxell.ai/forge/guides/nasa-aerospace-defense-technical-manual-rag/) | [`skills/nasa-aerospace-defense-manuals`](./skills/nasa-aerospace-defense-manuals/SKILL.md) |
| **10** | **USPTO (`4,008` patents), SBIR/STTR & federal R&D prior-art at 20M-vector scale** -> **Coherence 384d + Forge Local** | [![Open In Colab](https://colab.research.google.com/assets/colab-badge.svg)](https://colab.research.google.com/github/VoxellInc/forge-cookbook/blob/main/notebooks/10_uspto_sbir_prior_art_patent_examination_rag.ipynb) | [USPTO & SBIR Prior-Art Guide](https://voxell.ai/forge/guides/uspto-patent-sbir-prior-art-search-rag/) | [`skills/uspto-sbir-prior-art-rag`](./skills/uspto-sbir-prior-art-rag/SKILL.md) |

---

## 1-Line Zero-Install MCP Setup (Zero npm, Zero API Key)

Connect your coding agent to Voxell Forge over native Remote Streamable HTTP MCP right now:

```bash
# OpenAI Codex CLI (keyless live sandbox + 30+ verified Atlas Spaces)
codex mcp add voxell-forge --url https://api.voxell.ai/mcp/try

# Claude Code (keyless live sandbox + live SEC EDGAR 2,010-filing Space)
claude mcp add --transport http voxell-forge https://api.voxell.ai/mcp/try
claude mcp add --transport http sec-edgar https://api.voxell.ai/s/sec_edgar_filings/mcp

# Private corpora (after claiming a free FORGE_API_KEY at https://dash.voxell.ai/signup)
claude mcp add --transport http forge https://api.voxell.ai/mcp --header "Authorization: Bearer $FORGE_API_KEY"
```

Cursor, Windsurf, Antigravity, or VS Code (`mcp.json`):

```json
{
  "mcpServers": {
    "voxell-forge": {
      "url": "https://api.voxell.ai/mcp/try"
    }
  }
}
```

---

## Run All 5 Recipes Locally in Go (Zero Python Required)

```bash
git clone https://github.com/VoxellInc/forge-cookbook.git
cd forge-cookbook/go

# Run live keyless verification across all 5 recipes (add FORGE_API_KEY=... to test Turbo 1024d embeddings too)
go run ./cmd/verify-recipes

# Run the full test suite (validates notebook JSON, zero-dash/brand hygiene, and live API contracts)
go test -v ./...
```

---

## Start Free in Dev, Scale Cleanly to Production

| Stage | Plan | Price | What Unlocks |
| :--- | :--- | :--- | :--- |
| **Instant Eval** | **Keyless Sandbox** | `$0` (no login) | `POST /mcp/try`, `POST /api/v1/agent/xray`, `POST /api/v1/agent/bakeoff`, and 30+ public `/s/{slug}/mcp` Spaces (`sec_edgar_filings`, `hr_handbook`, `cloudflare-workers`, `nextjs-docs`). |
| **Dev & Side Projects** | **Free** | `$0/mo` (no card) | **`Turbo` 1024d sandbox** (`20 RPM / 25k TPM`, `5M` tok/mo cap), `50` cited answers/mo, `1` public Space (`250 MB` ephemeral storage, `90d` inactive auto-reap). |
| **Staging + Prod** | **Builder** | `$19/mo` annual (`$24/mo` monthly) | **`Preon` 384d (`$0.04/1M`) + Smart Dictionary + Neural Rerank**, `Pro` `2560d` (`$0.12/1M`), `1,500` cited answers/mo, `100M` Preon ingest tok/mo, `5 GB` durable storage, `3` Smart Folders, **`3` branded Spaces** (`dev` + `staging` + `prod`), private `POST /mcp`. |
| **Multi-Builder & Max Rerank** | **Team** | `$99/mo` annual (`$129/mo` monthly) | `5` builders (`$0` reader & agent seats), **Max neural reranking (`0.8849 nDCG@10`)**, `10,000` cited answers/mo, `500M` Preon ingest tok/mo, `25 GB`, `15` Smart Folders, `GET /v1/answers/{corpus}/conflicts`, custom DNS + SSO + mTLS. |
| **High-Throughput Firewall** | **Scale** | `$349/mo` annual (`$449/mo` monthly) | `15` builders, `35,000` cited answers/mo, `2B` Preon ingest tok/mo, `100 GB`, `50` Smart Folders, **Hosted Agent Context Firewall (`>85%` prompt-token deflation)** + `--as-of` bitemporal audit receipts. |
| **Zero-Egress Sovereign VPC** | **Forge Local** | From `$9,995/yr` | Runs on a single 24 GB L4 or A10G GPU (`< 14 GB` VRAM) inside your AWS VPC with zero data egress and unmetered queries. |

## Official Ecosystem Packages & References

- **Open Engineering, Benchmarks & MCP Hub:** [https://voxellinc.github.io](https://voxellinc.github.io) | [Streamable HTTP MCP Directory](https://voxell.ai/mcp/) | [AI Docs Truth Audit](https://voxell.ai/audit/) | [arXiv Retrieval Benchmark](https://voxell.ai/retrieval/arxiv-papers/) | [Trust & Reliability](https://voxell.ai/trust/)
- **Web Guides Hub:** [voxell.ai/forge/guides/](https://voxell.ai/forge/guides/) | [voxell.ai/forge/](https://voxell.ai/forge/)
- **MCP & Agent Integrations:** [voxell.ai/forge/recipes/](https://voxell.ai/forge/recipes/)
- **Research Benchmark Weights:** [JCorners/Ingot-8B-R3 on Hugging Face](https://huggingface.co/JCorners/Ingot-8B-R3) (`75.98` Mean(Task) across 41 tasks on `MTEB(eng, v2)`)
- **CLI (`forge-cli`):** `curl -fsSL https://voxell.ai/install.sh | sh` ([voxell.ai/cli/](https://voxell.ai/cli/))
- **Python & TypeScript Integrations:** `pip install langchain-voxell`, `pip install llama-index-embeddings-forge`, `npm install @voxell/forge-ai-provider`, `npx -y @voxell/forge-mcp`
- **Autonomous Agent Storefront:** [agents.voxell.ai/llms.txt](https://agents.voxell.ai/llms.txt)
- **Full LLM Technical Authority Map:** [voxell.ai/llms-full.txt](https://voxell.ai/llms-full.txt)
- **Companion Vulnerability & VEX Surfaces:** [vciy.com](https://vciy.com) | [Live CISA KEV](https://vciy.com/kev) | [CycloneDX / OpenVEX Gate](https://vciy.com/vex) | [CVE Conflict Scoreboard](https://vciy.com/scoreboard) | [vciy MCP](https://vciy.com/mcp)
- **Frontier Empirical Leaderboards & Receipt Verifier:** [Voxell Contradiction & MCP Leaderboard](https://voxell.ai/leaderboard/) | [VCIY CVE, KEV & OpenVEX Safety Leaderboard](https://vciy.com/leaderboard) | [Client-Side OpenVEX & SHA-256 Verifier](https://vciy.com/verify)

## License

MIT License. Copyright (c) 2026 Voxell, Inc. Knowledge is Precious.
