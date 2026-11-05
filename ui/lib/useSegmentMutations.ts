"use client";
import { useApi } from "./useApi";
import { useInvalidateSegment } from "./useInvalidateSegment";
import type { SegmentPatch } from "./segments";

export function useSegmentMutations(id: string) {
  const api = useApi();
  const invalidate = useInvalidateSegment(id);
  const update = api.useMutation("patch", "/segments/{id}");
  const remove = api.useMutation("delete", "/segments/{id}");
  const rebuild = api.useMutation("post", "/segments/{id}/rebuild");
  async function save(body: SegmentPatch) {
    const saved = await update.mutateAsync({ params: { path: { id } }, body });
    await invalidate();
    return saved;
  }
  async function deleteSegment() {
    await remove.mutateAsync({ params: { path: { id } } });
    await invalidate();
  }
  async function rebuildSegment() {
    await rebuild.mutateAsync({ params: { path: { id } } });
    await invalidate();
  }
  return { update, remove, rebuild, save, deleteSegment, rebuildSegment };
}
