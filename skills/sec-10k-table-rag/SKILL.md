---
name: sec-10k-table-rag
description: Fix shattered multi-column PDF tables and financial grids in SEC 10-K, 10-Q, and earnings RAG pipelines using Voxell Forge structure-aware ingest and cited answers.
---

# SEC 10-K & Multi-Column PDF Table RAG Skill

## When to Use

Trigger when fixed-token PDF chunkers split table column headers (`2026`, `2025`, `% Change`) from row values, scramble multi-column financial filings, or hallucinate operating income numbers across business segments.

## Step 1: Verify Live Against 2,010 SEC EDGAR Filings (Zero API Key)

Call the keyless `sec_edgar_filings` Streamable HTTP MCP Space:

```bash
curl -sS -X POST https://api.voxell.ai/s/sec_edgar_filings/mcp \
  -H "Content-Type: application/json" \
  -H "Accept: application/json, text/event-stream" \
  -d '{
    "jsonrpc": "2.0",
    "id": 1,
    "method": "tools/call",
    "params": {
      "name": "ask_cited_answer",
      "arguments": {
        "query": "Compare AECO and Field Systems segment revenue and operating income for the second quarter",
        "top_k": 3
      }
    }
  }'
```

## Step 2: Ingest Your Own Filings (Free Dev Space -> Builder Prod)

1. Install `forge-cli` and claim `1` free Space (`$0/mo`, no card) at `https://dash.voxell.ai/signup`:
   ```bash
   curl -fsSL https://voxell.ai/install.sh | sh
   forge-cli up ./filings/*.pdf --corpus sec-dev
   forge-cli ask "What was Q2 operating margin by segment?" --corpus sec-dev
   ```
2. Upgrade to **Builder (`$19/mo` annual / `$24/mo` monthly)** when promoting from `1` dev Space to `dev + staging + prod` (`3` durable Spaces, `3` Smart Folders, `5 GB` storage, `Preon` `384d` + Smart Dictionary + Neural Rerank) or **Team (`$99/mo` annual)** for `10,000` Max cited answers/mo and `GET /conflicts`.
