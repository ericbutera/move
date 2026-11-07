"use client";

import toast from "react-hot-toast";
import { useApi } from "./useApi";
import { useInvalidateSegment } from "./useInvalidateSegment";

export function useSegmentStar(id: string) {
  const mutation = useApi().useMutation("patch", "/segments/{id}/star");
  const invalidate = useInvalidateSegment(id);
  async function save(starred: boolean) {
    await mutation.mutateAsync({ params: { path: { id } }, body: { starred } });
    await invalidate();
    toast.success(starred ? "Segment starred." : "Segment unstarred.");
  }
  return { pending: mutation.isPending, save };
}
