---
name: pgvector-matryoshka-no-rerank-tax
description: Fix pgvector 2000-dimension HNSW errors (index row requires bytes maximum size is 8191) and replace $1,400+/mo external reranker bills with server-side L2-normalized Matryoshka embeddings.
---

# pgvector Matryoshka & Rerank-Tax Elimination Skill

## When to Use

Trigger when Postgres `pgvector` fails with `column cannot have more than 2000 dimensions for hnsw index` or `index row requires ... bytes, maximum size is 8191` on `3072d` vectors, or when per-query external reranker APIs inflate monthly RAG TCO.

## Step 1: Fit `pgvector` HNSW Immediately

1. **Free Sandbox (`Turbo` `1024d`, `$0`):** Fits `vector(1024)` natively with zero truncation needed.
2. **Compact Paid Default (`Preon` `384d`, `$0.04/1M` tokens):** Fits `vector(384)` natively with Smart Dictionary conditioning and `6.67x` smaller storage footprint than `2560d`.
3. **High-Precision Matryoshka (`Pro` `256..2560d`, `$0.12/1M` tokens):** Request `dimensions: 1536` (or `1024`, `512`, `256`) on `POST https://api.voxell.ai/v1/embeddings`; Voxell slices and L2-normalizes on GPU before returning.

```sql
CREATE EXTENSION IF NOT EXISTS vector;

CREATE TABLE documents (
  id bigserial PRIMARY KEY,
  doc_name text NOT NULL,
  content text NOT NULL,
  embedding vector(1024) NOT NULL
);

CREATE INDEX documents_embedding_hnsw_idx
  ON documents USING hnsw (embedding vector_cosine_ops);
```

## Step 2: Drop External Per-Query Reranker Fees

Verify TCO and quality lift keylessly via `POST https://api.voxell.ai/api/v1/agent/bakeoff` (`tco_comparison_usd` compares `$420+/mo` 4-vendor stacks against **Builder `$19/mo` annual**). Ecosystem packages: `pip install langchain-voxell`, `pip install llama-index-embeddings-forge`, `npm install @voxell/forge-ai-provider`.
