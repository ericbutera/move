import { apiClient } from "../apiClient";
import type { components } from "../openapi";

export async function submitImport(
  apiURL: string,
  fileID: string,
  signal: AbortSignal,
) {
  const { data } = await apiClient(apiURL).POST("/activities/import", {
    body: { file_id: fileID },
    signal,
  });
  if (!data) throw new Error("Import submission response is missing.");
  return data;
}

export type ActivityImport = components["schemas"]["ActivityImport"];

export async function listImports(
  apiURL: string,
  page: number,
  signal: AbortSignal,
) {
  const { data } = await apiClient(apiURL).GET("/activities/import", {
    params: { query: { page, per_page: 20 } },
    signal,
  });
  if (!data) throw new Error("Upload history is unavailable.");
  return data;
}
export async function importDetails(
  apiURL: string,
  id: string,
  signal: AbortSignal,
) {
  const { data } = await apiClient(apiURL).GET("/activities/imports/{id}", {
    params: {
      path: { id },
    },
    signal,
  });
  if (!data) throw new Error("Upload results are unavailable.");
  return data;
}
export function retryAvailable(
  upload: Pick<ActivityImport, "status" | "file_id">,
) {
  return (
    Boolean(upload.file_id) &&
    ["failed", "cancelled", "not_submitted"].includes(upload.status)
  );
}
export function importActive(upload: ActivityImport) {
  return upload.status === "processing";
}
