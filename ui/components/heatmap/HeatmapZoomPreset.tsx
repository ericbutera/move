"use client";
import type { HeatmapViewAction } from "@/lib/heatmapView";
export type HeatmapZoomActions = {
  change: (action: HeatmapViewAction) => void;
  canFit: boolean;
};
export default function HeatmapZoomPreset({
  view,
}: {
  view?: HeatmapZoomActions;
}) {
  return (
    <details name="heatmap-menu" className="dropdown dropdown-end">
      <summary className="btn btn-sm btn-ghost">Zoom preset</summary>
      <div className="dropdown-content z-30 mt-2 w-40 rounded-box border border-base-300 bg-base-100 p-2 shadow-xl">
        {(["region", "full"] as const).map((action) => (
          <button
            key={action}
            className="btn btn-sm btn-ghost w-full justify-start"
            type="button"
            disabled={!view || (action === "full" && !view.canFit)}
            onClick={(event) => {
              event.currentTarget.closest("details")?.removeAttribute("open");
              view?.change(action);
            }}
          >
            {action === "region" ? "Region" : "Full"}
          </button>
        ))}
      </div>
    </details>
  );
}
