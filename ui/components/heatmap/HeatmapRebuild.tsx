"use client";
import toast from "react-hot-toast";
import { useApi } from "@/lib/useApi";
export default function HeatmapRebuild() {
  const mutation = useApi().useMutation("post", "/maps/rebuild", {
    onSuccess: () => toast.success("Map rebuilding queued."),
  });
  return (
    <div>
      <button
        className="btn btn-sm btn-outline"
        type="button"
        disabled={mutation.isPending}
        onClick={() => mutation.mutate({})}
      >
        Rebuild saved maps
      </button>
    </div>
  );
}
