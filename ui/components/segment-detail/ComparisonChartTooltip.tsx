import {
  formatDistance,
  formatDuration,
  formatElevation,
} from "@/lib/activityFormatting";
import { useUnitSystem } from "@/lib/unitPreferences";
import { profilePointAt } from "@/lib/segmentProfile";
import {
  liveRows,
  pointAt,
  type Attempt,
  type SegmentPoint,
} from "@/lib/segmentDetail";
import EffortTelemetry from "./EffortTelemetry";
import EffortMarker from "./EffortMarker";
type Props = {
  active?: boolean;
  label?: string | number;
  points: SegmentPoint[];
  efforts: Attempt[];
};
export default function ComparisonChartTooltip({
  active,
  label,
  points,
  efforts,
}: Props) {
  const units = useUnitSystem();
  if (!active || typeof label !== "number") return null;
  const distance = points.at(-1)?.distance_meters ?? 0;
  const progress = distance > 0 ? label / distance : 0;
  return (
    <div className="max-w-sm rounded-box border border-base-300 bg-base-100 p-3 text-xs shadow-xl">
      <div className="mb-2 flex gap-3 font-semibold">
        <span>{formatDistance(label, units)}</span>
        <span>
          {formatElevation(profilePointAt(points, label)?.elevation_m, units)}
        </span>
      </div>
      {liveRows(efforts, 0).map((row) => {
        const point = pointAt(row.effort.points, progress, "progress");
        return (
          <div key={row.effort.id} className="border-t border-base-300 py-2">
            <div className="mb-2 flex items-center gap-2">
              <EffortMarker row={row} />
              <span className="truncate">{row.effort.title}</span>
              <span className="ml-auto whitespace-nowrap">
                {formatDuration(point?.elapsed_seconds)}
              </span>
            </div>
            <EffortTelemetry point={point} />
          </div>
        );
      })}
    </div>
  );
}
