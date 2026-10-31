import { apiClient } from "../apiClient";
import type { ImportCommand } from "../activities/types";
import { validateActivity } from "./validation";

export async function uploadActivity(
  file: File,
  apiURL: string,
  signal: AbortSignal,
): Promise<ImportCommand> {
  validateActivity(file);
  const { data } = await apiClient(apiURL).POST("/uploads/activities", {
    params: { query: { filename: file.name } },
    // OpenAPI represents binary request bodies as strings; send the File bytes unchanged.
    body: file as unknown as string,
    bodySerializer: (body) => body,
    headers: { "Content-Type": "application/octet-stream" },
    signal,
  });
  if (!data) throw new Error("Upload response is missing.");
  return data;
}
