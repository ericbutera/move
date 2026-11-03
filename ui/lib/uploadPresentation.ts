import type { components } from "./openapi";
import fileExtensions from "./manualUploadFileTypes.json";

export type UploadReceipt = components["schemas"]["Upload"];
export function uploadActive(upload: UploadReceipt) {
  return upload.status === "queued" || upload.status === "processing";
}

export function validateActivityFile(file: Pick<File, "name" | "size">) {
  if (file.size > 50 * 1024 * 1024) return "File exceeds the 50 MB limit.";
  const dot = file.name.lastIndexOf(".");
  const extension = file.name.slice(dot).toLowerCase();
  if (!fileExtensions.includes(extension))
    return "Choose a FIT, TCX or GPX file.";
  if (file.size === 0) return "The file is empty.";
  return null;
}

export function formatBytes(bytes: number) {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}

export function uploadBadge(status: UploadReceipt["status"]) {
  const tones = {
    queued: "badge-warning",
    processing: "badge-info",
    completed: "badge-success",
    failed: "badge-error",
    cancelled: "badge-neutral",
  };
  return `badge badge-outline uppercase ${tones[status]}`;
}

export type UploadMessage = { file: string; error: boolean; text: string };

export function activityUploadRequest(file: File) {
  return {
    params: { query: { filename: file.name } },
    body: file as unknown as string,
    bodySerializer: (body: unknown) => body as BodyInit,
    headers: { "Content-Type": "application/octet-stream" },
  };
}

export async function queueUpload(
  file: File,
  send: (file: File) => Promise<UploadReceipt>,
): Promise<UploadMessage> {
  try {
    const invalid = validateActivityFile(file);
    if (invalid) throw new Error(invalid);
    const result = await send(file);
    return {
      file: file.name,
      error: result.status === "failed",
      text: result.message ?? `Queued ${file.name} for processing.`,
    };
  } catch (error) {
    return {
      file: file.name,
      error: true,
      text:
        error instanceof Error
          ? error.message
          : "The upload failed. Try again.",
    };
  }
}
