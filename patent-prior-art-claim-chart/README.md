# Patent & NASA NPL Prior-Art Claim Chart Starter (`.mcp.json` + `CLAUDE.md`)

Drop-in HTTP MCP starter kit for **Claude Code**, **Cursor**, and **OpenAI Codex CLI** that searches across both verified USPTO patents (`https://voxell.ai/s/uspto_patents/mcp`, `4,008` patent documents) and federal non-patent literature on the NASA Technical Reports Server (`https://voxell.ai/s/nasa_technical_reports/mcp`, `1,210` reports), paired with `forge_xray_audit` (`https://api.voxell.ai/mcp`) for draft specification vs claim consistency checks.

- **1-Click Auto-Executing USPTO & NASA MCP Proofs:** [Run USPTO Electromigration Proof](https://voxell.ai/mcp/?space=uspto_patents&q=Black%27s+equation+electromigration+mean+time+to+failure+current+density#mcp-live-demo) | [Run NASA Cryogenic Boil-Off Proof](https://voxell.ai/mcp/?space=nasa_technical_reports&q=cryogenic+liquid+hydrogen+zero+boil-off+active+cooling#mcp-live-demo)
- **USPTO (`90%` answer@1, `97%` answer@3) & NASA NTRS (`78.4%` answer@1, `92%` answer@3) Retrieval Receipts:** [https://voxell.ai/retrieval/](https://voxell.ai/retrieval/)
- **Public Documentation Truth Auditor:** [https://voxell.ai/audit/](https://voxell.ai/audit/)

## 30-Second Setup

### Option A: Copy Into Your Working Directory (Claude Code / Cursor)

```bash
mkdir -p my-claim-chart && cd my-claim-chart
curl -fsSLO https://raw.githubusercontent.com/VoxellInc/forge-cookbook/main/patent-prior-art-claim-chart/.mcp.json
curl -fsSLO https://raw.githubusercontent.com/VoxellInc/forge-cookbook/main/patent-prior-art-claim-chart/CLAUDE.md
mkdir -p .cursor && cp .mcp.json .cursor/mcp.json
claude
```

### Option B: Register Directly via CLI

```bash
claude mcp add --transport http uspto-patents https://voxell.ai/s/uspto_patents/mcp
claude mcp add --transport http nasa-technical-reports https://voxell.ai/s/nasa_technical_reports/mcp
claude mcp add --transport http voxell-forge https://api.voxell.ai/mcp

codex mcp add uspto-patents --url https://voxell.ai/s/uspto_patents/mcp
codex mcp add nasa-technical-reports --url https://voxell.ai/s/nasa_technical_reports/mcp
codex mcp add voxell-forge --url https://api.voxell.ai/mcp
```

## Reproducible Live Prompts

Paste any of these prompts into Claude Code or Cursor inside this directory:

1. **USPTO + NASA NTRS Prior-Art Claim Chart (Spacecraft Electronics Thermal Management):**
   > Build an element-by-element prior-art claim chart for this draft independent claim across `uspto-patents` and `nasa-technical-reports`:
   > "1. A spacecraft electronics thermal management assembly comprising: (a) an active electronic heat source coupled to a heat spreader via a high-conductivity joining interface; (b) a heat-pipe conductive and emissive cooling path operable without convective airflow; and (c) redundant thermostats mounted along the heat pipe configured to prevent overheat conditions."
   > Quote verbatim passages with document IDs and identify single-reference vs Section 103 combination coverage.

2. **White-Space & Novelty Gap Discovery:**
   > Search `uspto-patents` and `nasa-technical-reports` for fault-tolerant supersonic inlet control valves and propulsion actuator redundancy. Summarize what is explicitly disclosed in prior art vs open technical gaps suitable for narrow dependent claims.

3. **Draft Specification vs Claims Contradiction Audit:**
   > Compare a draft summary section stating "operating temperature range of -40 C to 125 C with copper-water heat pipes" against a detailed embodiment stating "operating temperature range of 0 C to 85 C only" using `forge_xray_audit`, then cross-check prior-art operating envelopes in `nasa-technical-reports`.

## Verify Endpoints Directly (`curl`)

```bash
curl -sS -X POST https://voxell.ai/s/uspto_patents/mcp \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"search_verified_docs","arguments":{"query":"thermal management heat spreader spacecraft","top_k":2}}}'

curl -sS -X POST https://voxell.ai/s/nasa_technical_reports/mcp \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"search_verified_docs","arguments":{"query":"spacecraft heat pipe redundant thermostats","top_k":2}}}'
```

## Scaling to Private Patent Portfolios

Index private invention disclosures, office actions, or full CPC patent slices via `https://api.voxell.ai/mcp` (`$0` Free, `$10` PAYG Wallet / `2,000` cited answers, `$24/mo` Builder, `$129/mo` Team, or zero-egress `Forge Local` VPC at [voxell.ai/pricing](https://voxell.ai/pricing/)).
