---
name: cmmc-cui-nist-vpc-rag
description: Build zero-egress RAG and MCP agents for CMMC 2.0, DFARS 252.204-7012, CUI, NIST SP 800-171, and NIST AI 600-1 workloads, transitioning from keyless NIST AI RMF tests to single-GPU AWS Marketplace Sovereign VPC deployment.
---

# CMMC, CUI & NIST AI RMF Sovereign VPC RAG Skill

## When to Use

Trigger when defense contractors, federal systems integrators, or compliance teams need grounded retrieval over System Security Plans (SSPs), POA&Ms, CUI technical packages, or NIST SP 800-171 / NIST AI 600-1 controls without sending sensitive documents to multi-tenant commercial APIs.

## Step 1: Verify Grounded NIST AI 600-1 Controls Keylessly

```bash
curl -sS -X POST https://api.voxell.ai/s/nist-ai-rmf/mcp \
  -H "Content-Type: application/json" \
  -H "Accept: application/json, text/event-stream" \
  -d '{
    "jsonrpc": "2.0",
    "id": 1,
    "method": "tools/call",
    "params": {
      "name": "search_verified_docs",
      "arguments": {
        "query": "NIST AI 600-1 confabulation provenance contradiction mitigations",
        "top_k": 2
      }
    }
  }'
```

## Step 2: Deploy Inside Your AWS VPC via AWS Marketplace (Zero Data Egress)

1. **Unclassified public policy prototyping (`$0/mo`):** Test non-CUI reference docs on Free (`Turbo` `1024d` + `1` Space) or `Builder` (`$39/mo` annual).
2. **CUI / Air-Gapped Enclave Production:** Procure **Forge Local Sovereign VPC** (`https://voxell.ai/pricing/#forge-local`, from `$9,995/yr` Dev/PoC, `$29,995/yr` Production) or **Forge Local Unlimited Embedder** (`https://voxell.ai/local-embedder/`) via **AWS Marketplace** (draws down committed AWS EDP). Runs all 5 retrieval stages in `< 14 GB` VRAM on one `24 GB` `g6.xlarge` (L4) or `g5.xlarge` (A10G) GPU with offline Ed25519 `license.key` or IMDSv2 verification and zero outbound network calls.
