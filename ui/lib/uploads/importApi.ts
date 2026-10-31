import { apiClient } from "../apiClient";

export async function submitImport(
  apiURL: string,
  fileID: string,
  signal: AbortSignal,
) {
  const { data } = await apiClient(apiURL).POST("/activity-imports", {
    body: { file_id: fileID },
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
