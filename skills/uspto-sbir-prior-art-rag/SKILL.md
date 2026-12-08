---
name: uspto-sbir-prior-art-rag
description: Run high-precision prior-art, patent claim, and federal SBIR/STTR R&D technical evaluation search over USPTO patents using C_corpus conditioning and single-GPU Sovereign VPC scale.
---

# USPTO Patent, SBIR/STTR & Federal R&D Prior-Art Search Skill

## When to Use

Trigger when patent examiners, national lab tech-transfer offices, SBIR/STTR topic authors, or defense R&D scouts need to separate overlapping apparatus/method claims or keep pre-publication invention disclosures inside a private VPC.

## Step 1: Search 4,008 Live USPTO Patents Keylessly (`uspto_patents`)

```bash
curl -sS -X POST https://api.voxell.ai/s/uspto_patents/mcp \
  -H "Content-Type: application/json" \
  -H "Accept: application/json, text/event-stream" \
  -d '{
    "jsonrpc": "2.0",
    "id": 1,
    "method": "tools/call",
    "params": {
      "name": "search_verified_docs",
      "arguments": {
        "query": "independent claim apparatus computing device communications method",
        "top_k": 2
      }
    }
  }'
```

## Step 2: Scale to 20M+ Patent & Grant Vectors on One VPC GPU

- **Benchmark Provenance:** Voxell Forge's locked `378,252`-passage USPTO benchmark (`https://voxell.ai/retrieval/uspto-patents/`) achieves `86.5%` Top-1 and `91.5%` Top-3 accuracy.
- **Pre-Publication Disclosure Confidentiality:** Deploy **Voxell Coherence** (`https://voxell.ai/coherence/`, compact `384d` mode fitting `18M-20M+` exact vectors on one `24 GB` GPU) or **Forge Local** (`https://voxell.ai/pricing/#forge-local`) via **AWS Marketplace** so confidential invention disclosures and SBIR proposals never transit external SaaS APIs.
