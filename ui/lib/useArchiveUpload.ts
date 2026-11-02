"use client";

import { useRouter } from "next/navigation";
import { useApi } from "./useApi";
import type { components } from "./openapi";

type Provider = components["schemas"]["ArchiveStatus"]["provider"];

export function useArchiveUpload() {
  const api = useApi();
  const router = useRouter();
  const upload = api.useMutation("post", "/uploads/archives", {
    onSuccess: (result) => router.push(`/imports/${result.id}`),
  });
  return {
    ...upload,
    upload: (file: File, provider: Provider) =>
      upload.mutate({
        params: { query: { filename: file.name, provider } },
        body: file as unknown as string,
        bodySerializer: (body: unknown) => body as BodyInit,
        headers: { "Content-Type": "application/octet-stream" },
      }),
  };
}
