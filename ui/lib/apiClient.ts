import createClient from "openapi-fetch";
import type { paths } from "./openapi";
import { fetchWithRequestContext } from "./api";

export function apiClient(baseUrl: string) {
  return createClient<paths>({ baseUrl, fetch: fetchWithRequestContext });
}
