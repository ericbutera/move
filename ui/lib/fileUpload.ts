export function fileUploadRequest(file: File) {
  return {
    params: { query: { filename: file.name } },
    body: file as unknown as string,
    bodySerializer: (body: unknown) => body as BodyInit,
    headers: { "Content-Type": "application/octet-stream" },
  };
}
