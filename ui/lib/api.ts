import { createApiError } from "./apiErrors";
import { requestWithContext } from "./apiRequest";

async function errorBody(response: Response): Promise<unknown> {
  if (!response.headers.get("content-type")?.includes("application/json"))
    return undefined;
  try {
    return await response.clone().json();
  } catch {
    return undefined;
  }
}

export const fetchWithRequestContext: typeof fetch = (input, init) =>
  fetchWithCredentials(requestWithContext(input, init));

export async function fetchWithCredentials(
  input: RequestInfo | URL,
  init?: RequestInit,
) {
  const response = await fetch(input, { ...init, credentials: "include" });
  if (!response.ok) throw createApiError(response, await errorBody(response));
  return response;
}
