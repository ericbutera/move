import { apiClient } from "../apiClient";
import type { components } from "../openapi";

export type Upload = components["schemas"]["Upload"];

export async function listUploads(
  apiURL: string,
  page: number,
  signal: AbortSignal,
) {
  const { data } = await apiClient(apiURL).GET("/uploads", {
    params: { query: { page, per_page: 20 } },
    signal,
  });
  if (!data) throw new Error("Upload history is unavailable.");
  return data;
}
export async function uploadDetails(
  apiURL: string,
  id: string,
  signal: AbortSignal,
) {
  const { data } = await apiClient(apiURL).GET("/uploads/{id}", {
    params: {
      path: { id },
    },
    signal,
  });
  if (!data) throw new Error("Upload results are unavailable.");
  return data;
}
export function retryAvailable(upload: Pick<Upload, "status">) {
  return ["failed", "cancelled", "not_submitted"].includes(upload.status);
}
export function uploadActive(upload: Upload) {
  return upload.status === "processing";
}
