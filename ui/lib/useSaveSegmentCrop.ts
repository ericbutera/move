"use client";
import toast from "react-hot-toast";
import { useRouter } from "next/navigation";
import { useApi } from "./useApi";
import { useInvalidateSegment } from "./useInvalidateSegment";
import type { BuilderSource } from "./segmentBuilder";
import type { components } from "./openapi";
export function useSaveSegmentCrop(source: BuilderSource) {
  const api = useApi(),
    router = useRouter();
  const create = api.useMutation("post", "/activities/{id}/segments");
  const invalidate = useInvalidateSegment();
  const mutation = create;
  async function save(crop: components["schemas"]["SegmentCrop"]) {
    if (mutation.isPending) return;
    try {
      const saved = await create.mutateAsync({
        params: { path: { id: source.activity_id } },
        body: crop,
      });
      await invalidate();
      toast.success("Segment saved.");
      router.push("/segments/" + saved.id);
    } catch {
      /* The shared mutation handler flashes the API error. */
    }
  }
  return { mutation, save };
}
