---
name: fix-narrow-cone-embeddings
description: Eliminate narrow-cone cosine similarity collapse (0.80+ scores across unrelated clauses) on legal contracts, compliance manuals, and code monorepos using Voxell Forge C_corpus conditioning.
---

# Fix Narrow-Cone Cosine Collapse Skill

## When to Use

Trigger when vanilla unconditioned embeddings cluster every legal clause, financial footnote, or Go/TypeScript handler into a narrow `0.78 - 0.88` cosine cone so top-k retrieval misses critical carve-outs (`Except for Excluded Claims`).

## Step 1: Benchmark Vanilla Cosine vs Voxell 5-Stage SOTA Keylessly

```bash
curl -sS -X POST https://api.voxell.ai/api/v1/agent/bakeoff \
  -H "Content-Type: application/json" \
  -d '{
    "documents": [
      {"name": "msa-sec-9-1.md", "text": "Section 9.1 General Cap. Except for Excluded Claims, neither party total aggregate liability under this Agreement shall exceed twelve (12) months of fees paid."},
      {"name": "msa-sec-9-2.md", "text": "Section 9.2 Excluded Claims. The liability cap in Section 9.1 shall NOT apply to Section 8 (IP Indemnification), gross negligence, or confidentiality breaches."},
      {"name": "msa-sec-4-1.md", "text": "Section 4.1 Payment. Customer shall pay all undisputed invoices within thirty (30) days."}
    ],
    "queries": ["Does the 12-month liability cap apply to IP indemnification claims?"]
  }'
```

## Step 2: Switch Embeddings to Free `Turbo` (1024d) or Conditioned `Pro` (2560d)

- **Zero-Cost Sandbox (`Turbo`, `$0`):** Point any OpenAI SDK client at `base_url="https://api.voxell.ai/v1"` with `model="turbo"` (`1024d`).
- **Dialect-Conditioned Production (`Builder` `$19/mo` annual):** Upload your corpus to a Forge Space so Smart Dictionary / `C_corpus` adapts subspace geometry at ingest with zero LLM fine-tuning job, backed by `Preon` (`384d`, `$0.04/1M` tokens), `Pro` (`2560d`, `$0.12/1M` tokens), and Neural Rerank.
