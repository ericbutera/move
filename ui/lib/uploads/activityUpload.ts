export function activityUploadOptions(file: File, signal: AbortSignal) {
  return {
    params: { query: { filename: file.name } },
    // OpenAPI represents binary request bodies as strings; send the File bytes unchanged.
    body: file as unknown as string,
    bodySerializer: (body: unknown) => body as BodyInit,
    headers: { "Content-Type": "application/octet-stream" },
    signal,
  };
}
