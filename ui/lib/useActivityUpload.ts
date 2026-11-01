"use client";

import { useApi } from "./useApi";

export function useActivityUpload() {
  const api = useApi();
  const mutation = api.useMutation("post", "/uploads/activities");
  return {
    ...mutation,
    mutate: (file: File) =>
      mutation.mutate({
        params: { query: { filename: file.name } },
        // The generated binary schema is a string; send the uploaded bytes unchanged.
        body: file as unknown as string,
        bodySerializer: (body: unknown) => body as BodyInit,
        headers: { "Content-Type": "application/octet-stream" },
      }),
  };
}
