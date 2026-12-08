---
name: mcp-context-firewall
description: Stop coding agents (Claude Code, OpenAI Codex CLI, Cursor, Windsurf, Antigravity) from burning 20,000+ prompt tokens per turn on raw HTML docs by connecting Voxell Forge Streamable HTTP MCP.
---

# MCP Context Firewall for Coding Agents Skill

## When to Use

Trigger when coding agents hit context-window compaction loops, burn rate limits reading full documentation pages, or hallucinate deprecated SDK flags.

## Step 1: Add Zero-Install Remote Streamable HTTP MCP (Zero npm, Zero Key)

```bash
# OpenAI Codex CLI
codex mcp add voxell-forge --url https://api.voxell.ai/mcp/try

# Claude Code
claude mcp add --transport http voxell-forge https://api.voxell.ai/mcp/try
```

Tools immediately available with zero credentials:
- `resolve_library_id`: Fuzzy-match 30+ verified Spaces (`cloudflare-workers`, `nextjs-docs`, `tailwind-css`, `docker-docs`, `kubernetes-docs`, `sec_edgar_filings`, `hr_handbook`, `hipaa-security-rule`).
- `query_verified_docs`: Return pruned, cited spans instead of raw HTML boilerplate.
- `forge_xray_audit` and `forge_bakeoff_compare`: Measure `tokens_saved_pct` and `token_firewall_estimate` on any custom doc set.

## Step 2: Connect Private Engineering Docs or Provision Autonomously

- **Human path:** Claim `1` free Space (`$0/mo`) or `3` private Spaces (**Builder `$39/mo` annual**) at `https://dash.voxell.ai/signup` and connect `https://api.voxell.ai/mcp` with `Authorization: Bearer $FORGE_API_KEY`.
- **Autonomous agent path:** Read `https://agents.voxell.ai/manifest.json` to acquire a standing `fk_` key via ZeroClick and authenticate with `ZC-Agent-Authorization: Bearer <fk_key>`.
