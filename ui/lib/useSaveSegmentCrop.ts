"use client";
import { useRouter } from "next/navigation";
import { useApi } from "./useApi";
import { useInvalidateSegment } from "./useInvalidateSegment";
import type { BuilderSource } from "./segmentBuilder";
import type { components } from "./openapi";
export function useSaveSegmentCrop(source: BuilderSource) {
  const api = useApi(),
    router = useRouter();
  const create = api.useMutation("post", "/activities/{id}/segments");
  const replace = api.useMutation("post", "/segments/{id}/route");
  const invalidate = useInvalidateSegment(source.edit?.id);
  const mutation = source.edit ? replace : create;
  async function save(crop: components["schemas"]["SegmentCrop"]) {
    if (mutation.isPending) return;
    try {
      const saved = source.edit
        ? await replace.mutateAsync({
            params: { path: { id: source.edit.id } },
            body: { segment_sha256: source.edit.sha256, crop },
          })
        : await create.mutateAsync({
            params: { path: { id: source.activity_id } },
            body: crop,
          });
      await invalidate();
      router.push("/segments/" + saved.id + (source.edit ? "?efforts=" : ""));
    } catch {
      /* Show the mutation error beside the save control. */
    }
  }
  return { mutation, save };
}
