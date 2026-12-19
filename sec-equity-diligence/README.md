# SEC Equity Diligence Starter (`.mcp.json` + `CLAUDE.md`)

Drop-in HTTP MCP starter kit for **Claude Code**, **Cursor**, and **OpenAI Codex CLI** that pairs the public `sec_edgar_filings` Space (`https://voxell.ai/s/sec_edgar_filings/mcp`, `2,010` SEC Form 10-K and 10-Q filings) with Voxell Forge's keyless `forge_xray_audit` cross-document contradiction scanner (`https://api.voxell.ai/mcp`). Zero API key, zero Python environment, and zero local vector database required.

- **1-Click Auto-Executing SEC 10-K MCP Proof:** [https://voxell.ai/mcp/?space=sec_edgar_filings&q=NVIDIA+Level+3+equity+derivative+warrant+fair+value+gains#mcp-live-demo](https://voxell.ai/mcp/?space=sec_edgar_filings&q=NVIDIA+Level+3+equity+derivative+warrant+fair+value+gains#mcp-live-demo)
- **SEC & Public Corpus Retrieval Receipts (`93.5%` answer@1, `97%` answer@3 on SEC):** [https://voxell.ai/retrieval/](https://voxell.ai/retrieval/)
- **Public Documentation Truth Auditor:** [https://voxell.ai/audit/](https://voxell.ai/audit/)

## 30-Second Setup

### Option A: Copy Into Your Working Directory (Claude Code / Cursor)

```bash
mkdir -p my-sec-diligence && cd my-sec-diligence
curl -fsSLO https://raw.githubusercontent.com/VoxellInc/forge-cookbook/main/sec-equity-diligence/.mcp.json
curl -fsSLO https://raw.githubusercontent.com/VoxellInc/forge-cookbook/main/sec-equity-diligence/CLAUDE.md
mkdir -p .cursor && cp .mcp.json .cursor/mcp.json
claude
```

### Option B: Register Directly via CLI

```bash
claude mcp add --transport http sec-edgar-filings https://voxell.ai/s/sec_edgar_filings/mcp
claude mcp add --transport http voxell-forge https://api.voxell.ai/mcp

codex mcp add sec-edgar-filings --url https://voxell.ai/s/sec_edgar_filings/mcp
codex mcp add voxell-forge --url https://api.voxell.ai/mcp
```

## Reproducible Live Prompts

Paste any of these prompts into Claude Code or Cursor inside this directory:

1. **10-K vs 10-Q Revenue Recognition & Quarter-End Sales Concentration Check:**
   > Search `sec-edgar-filings` for revenue recognition timing, long government/commercial sales cycles, and quarter-end sales concentration risks across 10-K and 10-Q filings. Then pass the top retrieved passages into `forge_xray_audit` to check for numeric or policy contradictions, and return a cited comparison table with exact accession paths.

2. **Liquidity, Debt Covenant & Cash-Flow Footnote Triage:**
   > Query `sec-edgar-filings` (`top_k: 10`) for credit facility financial covenants, minimum liquidity thresholds, and maturity schedules. Cross-check footnote passages against MD&A liquidity commentary with `forge_xray_audit` and flag any tightening terms or waivers.

3. **Item 1A Risk Factor Escalation Audit:**
   > Retrieve Item 1A Risk Factor passages covering supply-chain concentration, export controls, or customer concentration from `sec-edgar-filings`. Run `forge_xray_audit` across the retrieved sections and summarize concrete risk language vs generic boilerplate.

## Verify Endpoints Directly (`curl`)

```bash
curl -sS -X POST https://voxell.ai/s/sec_edgar_filings/mcp \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"search_verified_docs","arguments":{"query":"revenue recognition sales cycle cash flows","top_k":3}}}'
```

## Private Deal-Room Corpora

Index private 10-Ks, earnings transcripts, and credit agreements by adding `Authorization: Bearer ${FORGE_API_KEY}` to `https://api.voxell.ai/mcp` (`$0` Free, `$10` PAYG Wallet / `2,000` cited answers, `$24/mo` Builder, `$129/mo` Team at [voxell.ai/pricing](https://voxell.ai/pricing/)).
