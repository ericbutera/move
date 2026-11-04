"use client";

import { useApi } from "./useApi";
import { useInvalidateActivity } from "./useInvalidateActivity";

export function useActivityRebuild(id: string) {
  const api = useApi();
  const invalidate = useInvalidateActivity(id);
  const rebuild = api.useMutation("post", "/activities/{id}/rebuild");
  const reprocess = api.useMutation("post", "/activities/{id}/reprocess");
  async function queue(original: boolean) {
    const mutation = original ? reprocess : rebuild;
    await mutation.mutateAsync({ params: { path: { id } } });
    await invalidate(false);
  }
  const choices = [
    { label: "Rebuild analysis", original: false },
    { label: "Reprocess original", original: true },
  ];
  return { rebuild, reprocess, queue, choices };
}
