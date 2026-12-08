---
name: federal-far-rfp-contradiction-xray
description: Audit federal RFP/solicitation amendments, FAR/DFARS clauses, SOWs, and ATO evidence packages for conflicting requirements using Voxell Corpus X-Ray and Coherence exact GPU k-NN.
---

# Federal FAR / RFP Amendment & ATO Contradiction X-Ray Skill

## When to Use

Trigger when capture managers, proposal engineers, or agency compliance officers must reconcile base RFPs against Solicitation Amendments (`0001` through `0005`), catch conflicting SLA/clearance rules, or generate reproducible `--as-of` bitemporal audit evidence.

## Step 1: Audit Solicitation Amendments Keylessly (`POST /api/v1/agent/xray`)

```bash
curl -sS -X POST https://api.voxell.ai/api/v1/agent/xray \
  -H "Content-Type: application/json" \
  -d '{
    "corpus_name": "rfp-amendment-check",
    "documents": [
      {
        "title": "RFP-Section-L-Base.md",
        "content": "# Section L.4 Technical Volume Page Limit\nOfferors shall submit a Technical Volume not to exceed 40 pages. Key personnel clearance verification is due within 30 days after award. SLA is 24 hours."
      },
      {
        "title": "RFP-Amendment-0003.md",
        "content": "# Section L.4 Technical Volume Page Limit\nOfferors shall not submit 40 pages; maximum Technical Volume is 25 pages. Key personnel clearance verification is required at proposal submission (0 days post-award). SLA is 4 hours."
      }
    ]
  }'
```

## Step 2: Scale to Exact `Recall = 1.0000` & Pre-Query Holds via AWS Marketplace

- **Voxell Coherence (`https://voxell.ai/coherence/`):** Eliminates the `22%` silent ground-truth drop of approximate HNSW indexes (`Recall = 1.0000` on GPU, `0 ms` index-rebuild blind window when late RFP amendments drop, `HTTP 409` conflict holds, and `--as-of` bitemporal replay). Available on Cloud (`Team` `$199/mo` annual / `Scale` `$499/mo` annual) or via **AWS Marketplace AMI / Private Offer**.
