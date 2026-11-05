"use client";
import { useApi } from "@/lib/useApi";
export default function HeatmapRebuild() {
  const mutation = useApi().useMutation("post", "/maps/rebuild");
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
      {mutation.isSuccess && (
        <p role="status" className="mt-2 text-sm">
          Map rebuilding queued. Your heatmap refreshes as rides finish
          processing.
        </p>
      )}
      {mutation.isError && (
        <p role="alert">Map rebuilding could not be queued.</p>
      )}
    </div>
  );
}
