import { apiClient } from "../apiClient";

export async function submitImport(
  apiURL: string,
  sourceID: string,
  signal: AbortSignal,
) {
  const { data } = await apiClient(apiURL).POST("/activity-imports", {
    body: { source_id: sourceID },
    signal,
  });
  if (!data) throw new Error("Import submission response is missing.");
  return data;
}
export async function importStatus(
  apiURL: string,
  id: string,
  signal: AbortSignal,
) {
  const { data } = await apiClient(apiURL).GET("/activity-imports/{id}", {
    params: { path: { id } },
    signal,
  });
  if (!data) throw new Error("Import status response is missing.");
  return data;
}
