"use client";

import toast from "react-hot-toast";
import { useApi } from "./useApi";
import { useInvalidateAdmin } from "./useInvalidateAdmin";

export type ActivityAction = "reprocess" | "rebuild" | "delete";
export const adminActivityActions = {
  reprocess: {
    title: "Reprocess activity",
    description:
      "Read the retained original again and rebuild its saved results. User edits are preserved.",
  },
  rebuild: {
    title: "Rebuild analysis",
    description: "Rebuild this activity's analysis from its saved recording.",
  },
  delete: {
    title: "Delete activity",
    description:
      "Delete this activity and remove it from its owner's saved results. The retained original is kept.",
  },
};

export function useAdminActivityActions(id: string) {
  const api = useApi();
  const invalidate = useInvalidateAdmin();
  const reprocess = api.useMutation("post", "/admin/activities/{id}/reprocess");
  const rebuild = api.useMutation("post", "/admin/activities/{id}/rebuild");
  const remove = api.useMutation("delete", "/admin/activities/{id}");
  return async (action: ActivityAction) => {
    const input = { params: { path: { id } } };
    switch (action) {
      case "reprocess":
        await reprocess.mutateAsync(input);
        break;
      case "rebuild":
        await rebuild.mutateAsync(input);
        break;
      case "delete":
        await remove.mutateAsync(input);
        break;
    }
    await invalidate();
    toast.success(
      action === "delete"
        ? "Activity deletion queued."
        : "Activity processing queued.",
    );
  };
}
