"use client";

import { useQueryClient } from "@tanstack/react-query";
import { useInvalidateActivityAnalyses } from "./useInvalidateActivityAnalyses";
import { useApi } from "./useApi";
import type { SegmentPatch } from "./segments";

export function useSegmentMutations(id: string) {
  const api = useApi();
  const invalidateAnalyses = useInvalidateActivityAnalyses();
  const cache = useQueryClient();
  const update = api.useMutation("patch", "/segments/{id}");
  const remove = api.useMutation("delete", "/segments/{id}");
  async function invalidate() {
    await Promise.all([
      cache.invalidateQueries({
        queryKey: api.queryOptions("get", "/segments").queryKey,
      }),
      cache.invalidateQueries({
        queryKey: api.queryOptions("get", "/segments/{id}", {
          params: { path: { id } },
        }).queryKey,
      }),
      invalidateAnalyses(),
    ]);
  }
  async function save(body: SegmentPatch) {
    const saved = await update.mutateAsync({ params: { path: { id } }, body });
    await invalidate();
    return saved;
  }
  async function deleteSegment() {
    await remove.mutateAsync({ params: { path: { id } } });
    await invalidate();
  }
  return { update, remove, save, deleteSegment };
}
