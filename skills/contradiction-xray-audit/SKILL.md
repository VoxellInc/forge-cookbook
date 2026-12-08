---
name: contradiction-xray-audit
description: Detect contradicting HR, refund, SLA, and compliance policies across corpus revisions before a RAG assistant serves revoked rules.
---

# Contradiction Detection & Policy Drift X-Ray Skill

## When to Use

Trigger when a knowledge base mixes 2024 and 2026 handbooks, legacy SLAs, or conflicting terms of service, or before deploying customer-facing cited answers.

## Step 1: Run a Live Keyless Contradiction X-Ray (`POST /api/v1/agent/xray`)

```bash
curl -sS -X POST https://api.voxell.ai/api/v1/agent/xray \
  -H "Content-Type: application/json" \
  -d '{
    "corpus_name": "policy-drift-audit",
    "documents": [
      {
        "title": "POL-HR-109-2024.md",
        "content": "# Section 2.1 Home Office Stipend\nFull-time employees receive an $850 stipend per year. Approval threshold is 0 days waiting period. SLA is 24 hours."
      },
      {
        "title": "POL-HR-109-2026.md",
        "content": "# Section 2.1 Home Office Stipend\nFull-time employees do not receive an $850 stipend; maximum stipend is $250 once every 36 months after 90 days waiting period. SLA is 72 hours."
      }
    ]
  }'
```

Inspect `free_findings` for `kind: "contradiction"`, `severity: "critical"`, `contradiction_penalty`, and the 24h `claim_url`.

## Step 2: Gate CI/CD Pull Requests & Production Corpora

1. Run local pre-merge checks with `forge-cli`:
   ```bash
   forge-cli audit ./docs --geo --contradictions
   ```
2. Enforce pre-query contradiction holds in production via `GET https://api.voxell.ai/v1/answers/{corpus}/conflicts` (**Team `$199/mo` annual**) and bitemporal `--as-of` audit queries (**Scale `$499/mo` annual**).
