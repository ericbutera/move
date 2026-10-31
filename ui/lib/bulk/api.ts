import { apiClient } from "../apiClient";
import type { components } from "../openapi";

export type Provider = "garmin" | "strava";
export type Progress = components["schemas"]["Progress"];

export async function history(
  apiURL: string,
  page: number,
  signal: AbortSignal,
) {
  const { data } = await apiClient(apiURL).GET("/bulk-imports", {
    params: { query: { page, per_page: 20 } },
    signal,
  });
  if (!data) throw new Error("Bulk import history is unavailable.");
  return data;
}
export async function progress(
  apiURL: string,
  id: string,
  signal: AbortSignal,
) {
  const { data } = await apiClient(apiURL).GET("/bulk-imports/{id}", {
    params: { path: { id } },
    signal,
  });
  if (!data) throw new Error("Bulk import progress is unavailable.");
  return data;
}
export async function items(apiURL: string, id: string, page: number) {
  const { data } = await apiClient(apiURL).GET("/bulk-imports/{id}/items", {
    params: { path: { id }, query: { page, per_page: 20 } },
  });
  if (!data) throw new Error("Bulk import results are unavailable.");
  return data;
}
export async function start(apiURL: string, id: string, signal?: AbortSignal) {
  const { data } = await apiClient(apiURL).POST("/bulk-imports/{id}/run", {
    params: { path: { id } },
    signal,
  });
  if (!data) throw new Error("Bulk import was not accepted.");
  return data;
}
export function active(job: Progress) {
  return ["uploading", "scanning", "processing"].includes(job.status);
}

export function pollInterval(
  job: Progress | undefined,
  accepted: string | null,
) {
  return job &&
    (active(job) || Boolean(accepted && job.attempt_id !== accepted))
    ? 1500
    : false;
}
