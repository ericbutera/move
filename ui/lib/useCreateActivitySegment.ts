"use client";
import { useRouter } from "next/navigation";
import { useApi } from "./useApi";
import { useInvalidateSegment } from "./useInvalidateSegment";
import type { components } from "./openapi";
export function useCreateActivitySegment(id: string) {
  const mutation = useApi().useMutation("post", "/activities/{id}/segments");
  const invalidate = useInvalidateSegment(),
    router = useRouter();
  async function save(body: components["schemas"]["SegmentCrop"]) {
    if (mutation.isPending) return;
    try {
      const saved = await mutation.mutateAsync({
        params: { path: { id } },
        body,
      });
      await invalidate();
      router.push("/segments/" + saved.id);
    } catch {
      /* The mutation error remains beside the save control. */
    }
  }
  return { mutation, save };
}
