import { apiClient } from "../apiClient";
import type { ImportCommand } from "../activities/types";
import type { UploadOptions } from "./types";
import { validateActivity } from "./validation";

export async function uploadActivity(
  file: File,
  options: UploadOptions,
): Promise<ImportCommand> {
  validateActivity(file);
  const { data } = await apiClient(options.apiURL).POST("/uploads/activities", {
    params: { query: { filename: file.name } },
    // OpenAPI represents binary request bodies as strings; send the File bytes unchanged.
    body: file as unknown as string,
    bodySerializer: (body) => body,
    headers: { "Content-Type": "application/octet-stream" },
    signal: options.signal,
  });
  if (!data) throw new Error("Upload response is missing.");
  options.onProgress(100);
  return data;
}
