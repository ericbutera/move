import { createApiError } from "./apiErrors";
import { requestWithContext } from "./apiRequest";

async function errorBody(response: Response): Promise<unknown> {
  const mediaType = response.headers.get("content-type")?.split(";")[0].trim();
  if (mediaType !== "application/json" && !mediaType?.endsWith("+json"))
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
