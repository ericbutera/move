"use client";

import toast from "react-hot-toast";
import { useApi } from "./useApi";
import { useInvalidateActivity } from "./useInvalidateActivity";
import type { ActivityPatch } from "./activityEdit";

export function useActivityMutations(id: string) {
  const api = useApi();
  const invalidate = useInvalidateActivity(id);
  const update = api.useMutation("patch", "/activities/{id}");
  const remove = api.useMutation("delete", "/activities/{id}");
  async function save(body: ActivityPatch) {
    const result = await update.mutateAsync({ params: { path: { id } }, body });
    await invalidate(false);
    toast.success("Activity saved.");
    return result;
  }
  async function deleteActivity() {
    await remove.mutateAsync({ params: { path: { id } } });
    await invalidate(true);
    toast.success("Activity deleted.");
  }
  return { update, remove, save, deleteActivity };
}
