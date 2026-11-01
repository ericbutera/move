import type { components } from "../openapi";

export type ActivityImport = components["schemas"]["ActivityImport"];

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
