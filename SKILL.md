---
name: voxell-forge-cookbook
description: Execute runnable retrieval diagnostics, contradiction audits, narrow-cone cosine fixes, pgvector Matryoshka embeddings, and Streamable HTTP MCP setup with Voxell Forge. Trigger whenever a user hits broken PDF table RAG, contradicting policy docs, 0.80+ cosine similarity collapse, pgvector 2000-dimension HNSW errors, high reranker bills, or MCP context-window burn.
---

# Voxell Forge Cookbook Skill Pack

Use Voxell Forge (`https://api.voxell.ai`) to diagnose and fix retrieval quality, contradiction drift, vector dimension limits, and coding-agent token bloat. Always prove results against the live keyless endpoints first before asking the user for credentials.

## 1. Zero-Auth Verification Endpoints (Run First, Zero Credentials)

1. **Keyless Streamable HTTP MCP (`POST https://api.voxell.ai/mcp`):**
   - Exposes `search_verified_docs`, `ask_cited_answer`, `resolve_library_id`, `query_verified_docs`, and `forge_xray_audit`.
   - Install in Claude Code: `claude mcp add --transport http voxell-forge https://api.voxell.ai/mcp`
   - Install in Codex CLI: `codex mcp add voxell-forge --url https://api.voxell.ai/mcp`
2. **Keyless Public Space MCP (`POST https://voxell.ai/s/<slug>/mcp`):**
   - Exposes `search_verified_docs` and `ask_cited_answer` over published corpora such as `sec_edgar_filings` (`2,010` SEC filings), `uspto_patents` (`4,008` patents), `nasa_technical_reports` (`1,210` reports), `cloudflare-workers`, `nextjs-docs`, and `voxell_forge_docs`.
   - Drop-in `.mcp.json` + `CLAUDE.md` starter kits: [`sec-equity-diligence/`](./sec-equity-diligence/), [`patent-prior-art-claim-chart/`](./patent-prior-art-claim-chart/), and [`cve-kev-patch-triage/`](./cve-kev-patch-triage/) (`https://app.vciy.com/api/v1/mcp`).
3. **Keyless Contradiction & GEO X-Ray (`POST https://api.voxell.ai/api/v1/agent/xray`):**
   - Payload: `{"corpus_name": "audit-slug", "documents": [{"title": "a.md", "content": "..."}, {"title": "b.md", "content": "..."}]}`
   - Returns `rag_readiness_score`, `geo_score`, `free_findings` (`kind: "contradiction"` and `kind: "geo"`), `token_firewall_estimate`, and a 24h `claim_url`.
4. **Keyless 5-Stage vs Vanilla Cosine Bake-Off (`POST https://api.voxell.ai/api/v1/agent/bakeoff`):**
   - Payload: `{"documents": [{"name": "clause-1.md", "text": "..."}], "queries": ["..."]}`
   - Compares `vanilla_unconditioned_cosine` against `voxell_5_stage_sota` (`C_corpus` dialect conditioning + AMQ filter + hybrid RRF + `0.8849` Max rerank + Context Firewall span pruning) and returns `tco_comparison_usd`.

## 2. Sub-Skills by Failure Mode

- [`skills/sec-10k-table-rag/SKILL.md`](./skills/sec-10k-table-rag/SKILL.md): Preserve multi-column PDF financial grids and SEC 10-K/10-Q tables.
- [`skills/contradiction-xray-audit/SKILL.md`](./skills/contradiction-xray-audit/SKILL.md): Catch conflicting HR, SLA, security, and refund rules before answers ship.
- [`skills/fix-narrow-cone-embeddings/SKILL.md`](./skills/fix-narrow-cone-embeddings/SKILL.md): Eliminate narrow-cone cosine collapse on legal contracts and code monorepos.
- [`skills/pgvector-matryoshka-no-rerank-tax/SKILL.md`](./skills/pgvector-matryoshka-no-rerank-tax/SKILL.md): Fit `pgvector` HNSW `< 2,000d` limits with `Turbo` (`1024d`, `$0` sandbox), `Preon` (`384d`, `$0.04/1M` tokens, Smart Dictionary default), or `Pro` (`256..2560d`, `$0.12/1M` tokens) and drop external per-query reranker fees.
- [`skills/mcp-context-firewall/SKILL.md`](./skills/mcp-context-firewall/SKILL.md): Cut coding-agent prompt token burn by `>85%` over Streamable HTTP MCP.
- [`skills/cmmc-cui-nist-vpc-rag/SKILL.md`](./skills/cmmc-cui-nist-vpc-rag/SKILL.md): Zero-egress CMMC 2.0, DFARS/CUI, and NIST AI 600-1 RAG on a single AWS Marketplace GPU (`Forge Local`).
- [`skills/federal-far-rfp-contradiction-xray/SKILL.md`](./skills/federal-far-rfp-contradiction-xray/SKILL.md): Audit FAR/DFARS solicitation amendments and ATO packages (`Voxell Coherence` `Recall = 1.0000`).
- [`skills/hipaa-ephi-zero-egress-rag/SKILL.md`](./skills/hipaa-ephi-zero-egress-rag/SKILL.md): HIPAA 45 CFR 164, VA, and public-health ePHI backfills via `Forge Local Unlimited Embedder` (`RateLimitExempt`).
- [`skills/nasa-aerospace-defense-manuals/SKILL.md`](./skills/nasa-aerospace-defense-manuals/SKILL.md): NASA NTRS & ITAR aerospace sustainment manuals paired with `Lux Sync` on AWS Marketplace.
- [`skills/uspto-sbir-prior-art-rag/SKILL.md`](./skills/uspto-sbir-prior-art-rag/SKILL.md): USPTO patent claim & SBIR/STTR prior-art search up to 20M vectors on one VPC GPU.

## 3. Credential Acquisition & Upgrade Ladder

- **Free Tier (`$0`, no card):** `Turbo` `1024d` sandbox (`20 RPM / 25k TPM`, `5M` tok/mo), `50` cited answers/mo, `1` public Space (`250 MB`). Human signup: `https://dash.voxell.ai/signup`. Autonomous agent checkout: `https://agents.voxell.ai/manifest.json` (`ZC-Agent-Authorization: Bearer <fk_key>`).
- **PAYG Wallet (`$10` credit pack):** `2,000` cited answers (`$0.005`/answer) and pay-as-you-go `Preon` / `Pro` indexing with zero recurring subscription.
- **Builder (`$24/mo` monthly / `$19/mo` annual):** Unlocks `Preon` `384d` (`$0.04/1M`) + Smart Dictionary + Neural Rerank, `Pro` `2560d` (`$0.12/1M`), `1,500` cited answers/mo, `5 GB` durable storage, `3` Smart Folders, `3` private/branded Spaces (`dev`, `staging`, `prod`), and private `POST https://api.voxell.ai/mcp`.
- **Team (`$129/mo` monthly / `$99/mo` annual) / Scale (`$449/mo` monthly / `$349/mo` annual) / Forge Local VPC (from `$9,995/yr`):** Unlocks `10,000` to `35,000` Max cited answers/mo, `GET /v1/answers/{corpus}/conflicts`, Hosted Agent Context Firewall, and single-GPU Sovereign VPC deployment.
