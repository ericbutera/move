import createFetchClient from "openapi-fetch";
import createQueryClient from "openapi-react-query";
import type { paths } from "./openapi";
import { fetchWithRequestContext } from "./api";

export function apiClient(baseUrl: string) {
  return createQueryClient(
    createFetchClient<paths>({ baseUrl, fetch: fetchWithRequestContext }),
  );
}
