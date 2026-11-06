"use client";
import toast from "react-hot-toast";
import { useApi } from "./useApi";
import { ACTIVITY_PROCESSING_CHOICES } from "./activityProcessing";
export function useActivityRebuild(id: string) {
  const api = useApi();
  const rebuild = api.useMutation("post", "/activities/{id}/rebuild");
  const reprocess = api.useMutation("post", "/activities/{id}/reprocess");
  async function queue(original: boolean) {
    const mutation = original ? reprocess : rebuild;
    await mutation.mutateAsync({ params: { path: { id } } });
    toast.success(
      original
        ? "Original reprocessing queued."
        : "Activity analysis rebuild queued.",
    );
  }
  return {
    rebuild,
    reprocess,
    queue,
    choices: ACTIVITY_PROCESSING_CHOICES,
    busy: rebuild.isPending || reprocess.isPending,
  };
}
export type ActivityRebuildControls = Pick<
  ReturnType<typeof useActivityRebuild>,
  "busy" | "choices" | "queue"
>;
