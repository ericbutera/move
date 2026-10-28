import { apiBaseUrls } from "./serverApi";

const READINESS_TIMEOUT_MS = 2000;

export function healthResponse() {
  return Response.json({ status: "healthy" });
}

export async function readinessResponse() {
  try {
    const [baseUrl] = apiBaseUrls();
    const upstream = await fetch(baseUrl + "/ready", {
      cache: "no-store",
      signal: AbortSignal.timeout(READINESS_TIMEOUT_MS),
    });
    if (upstream.ok) return Response.json({ status: "ready" });
  } catch {
    // Readiness is unavailable while the API or its database cannot serve.
  }
  return Response.json({ status: "unavailable" }, { status: 503 });
}
