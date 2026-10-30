import { apiClient } from "../apiClient";

export type ImportSelection = { id: string; allowDuplicates: boolean };

export async function submitImport(
  apiURL: string,
  selection: ImportSelection,
  signal: AbortSignal,
) {
  const { data } = await apiClient(apiURL).POST("/uploads/{id}/import", {
    params: { path: { id: selection.id } },
    body: { allow_duplicates: selection.allowDuplicates },
    signal,
  });
  if (!data) throw new Error("Import submission response is missing.");
  return data;
}

export async function importStatus(
  apiURL: string,
  selection: ImportSelection,
  signal: AbortSignal,
) {
  const { data } = await apiClient(apiURL).GET("/uploads/{id}/import", {
    params: {
      path: { id: selection.id },
      query: { allow_duplicates: selection.allowDuplicates },
    },
    signal,
  });
  if (!data) throw new Error("Import status response is missing.");
  return data;
}
