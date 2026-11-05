import { FontAwesomeIcon } from "@fortawesome/react-fontawesome";
import { faCircleQuestion } from "@fortawesome/free-solid-svg-icons";
import type { HeatmapPaletteId } from "@/lib/heatmapColors";
import HeatmapLegend from "./HeatmapLegend";
import HeatmapRebuild from "./HeatmapRebuild";
export default function HeatmapHelp({
  color,
  count,
}: {
  color: HeatmapPaletteId;
  count?: number;
}) {
  return (
    <details className="dropdown dropdown-end">
      <summary
        className="btn btn-circle btn-sm btn-ghost"
        aria-label="Heatmap help and legend"
        title="Heatmap help and legend"
      >
        <FontAwesomeIcon
          icon={faCircleQuestion}
          className="size-5"
          aria-hidden="true"
        />
      </summary>
      <div className="dropdown-content z-30 mt-2 max-h-[65dvh] w-[min(90vw,24rem)] space-y-3 overflow-y-auto rounded-box border border-base-300 bg-base-100 p-4 shadow-xl">
        <h2 className="font-semibold">Heatmap legend</h2>
        <p className="text-sm opacity-70">
          Each ride counts once along a path. Paths become more opaque as more
          rides use them. Your selected color and line width stay the same.
        </p>
        <HeatmapLegend color={color} />
        {count != null && (
          <p className="text-sm">{count.toLocaleString()} rides with routes</p>
        )}
        <p className="text-sm opacity-70">
          Indoor, virtual and non-cycling activities are excluded. Outdoor
          context may be unknown for older files. Dates select activity start
          times in UTC. Your routes remain private.
        </p>
        <HeatmapRebuild />
      </div>
    </details>
  );
}
