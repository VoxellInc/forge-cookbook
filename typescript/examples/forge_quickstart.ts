/**
 * Voxell Forge Zero-Dependency TypeScript Quickstart
 * Run with Node 20+, Bun, or Deno:
 *   node --experimental-strip-types typescript/examples/forge_quickstart.ts
 */

const FORGE_BASE = "https://api.voxell.ai";

async function runKeylessContradictionXray(): Promise<void> {
  const res = await fetch(`${FORGE_BASE}/api/v1/agent/xray`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({
      corpus_name: "ts-policy-check",
      documents: [
        {
          title: "POL-HR-109-2024.md",
          content:
            "# Section 2.1 Home Office Stipend\nFull-time employees receive an $850 stipend per year. Approval threshold is 0 days waiting period. SLA is 24 hours.",
        },
        {
          title: "POL-HR-109-2026.md",
          content:
            "# Section 2.1 Home Office Stipend\nFull-time employees do not receive an $850 stipend; maximum stipend is $250 once every 36 months after 90 days waiting period. SLA is 72 hours.",
        },
      ],
    }),
  });
  const data = await res.json();
  if (res.status === 429 && data?.code === "rate_limited") {
    console.log("[1/3] Keyless X-Ray per-IP hourly guard active:", data.error);
    return;
  }
  if (!res.ok) throw new Error(`xray failed: HTTP ${res.status}`);
  console.log("[1/3] Keyless X-Ray Grade:", data.grade, "RAG Readiness:", data.rag_readiness_score);
  console.log("      Findings:", JSON.stringify(data.free_findings, null, 2));
}

async function runKeylessSecEdgarMcp(): Promise<void> {
  const headers: Record<string, string> = {
    "Content-Type": "application/json",
    Accept: "application/json, text/event-stream",
  };
  if (process.env.FORGE_API_KEY) {
    headers["Authorization"] = `Bearer ${process.env.FORGE_API_KEY}`;
  }
  const res = await fetch(`${FORGE_BASE}/s/sec_edgar_filings/mcp`, {
    method: "POST",
    headers,
    body: JSON.stringify({
      jsonrpc: "2.0",
      id: 1,
      method: "tools/call",
      params: {
        name: "search_verified_docs",
        arguments: {
          query: "AECO segment revenue operating income second quarter",
          top_k: 2,
        },
      },
    }),
  });
  const rpc = await res.json();
  if (res.status === 429 && rpc?.error === "anonymous_rate_limited") {
    console.log("[2/3] Keyless MCP per-IP hourly guard active:", rpc.message);
    return;
  }
  if (!res.ok) throw new Error(`sec_edgar_filings MCP failed: HTTP ${res.status}`);
  const preview = String(rpc?.result?.content?.[0]?.text ?? "").slice(0, 360);
  console.log("[2/3] SEC EDGAR Keyless MCP Preview:\n", preview);
}

async function runOptionalTurboEmbeddings(): Promise<void> {
  const apiKey = process.env.FORGE_API_KEY;
  if (!apiKey) {
    console.log(
      "[3/3] Optional Turbo 1024d ($0/forever): set FORGE_API_KEY from https://dash.voxell.ai/signup to run /v1/embeddings."
    );
    return;
  }
  const res = await fetch(`${FORGE_BASE}/v1/embeddings`, {
    method: "POST",
    headers: {
      Authorization: `Bearer ${apiKey}`,
      "Content-Type": "application/json",
    },
    body: JSON.stringify({
      model: "turbo",
      input: [
        "Section 9.2 Excluded Claims: Liability cap does not apply to IP indemnification.",
      ],
    }),
  });
  if (!res.ok) throw new Error(`embeddings failed: HTTP ${res.status}`);
  const emb = await res.json();
  console.log(
    "[3/3] Turbo Embedding Vector Length:",
    emb?.data?.[0]?.embedding?.length
  );
}

async function main(): Promise<void> {
  await runKeylessContradictionXray();
  await runKeylessSecEdgarMcp();
  await runOptionalTurboEmbeddings();
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
