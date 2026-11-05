import {
  builderDistance,
  builderDuration,
  type BuilderPoint,
} from "@/lib/segmentBuilder";
import { formatDistance, formatDuration } from "@/lib/activityFormatting";
import { useUnitSystem } from "@/lib/unitPreferences";
export default function SegmentBuilderStats({
  points,
}: {
  points: BuilderPoint[];
}) {
  const units = useUnitSystem();
  const values = [
    [
      points.some((point) => point.distance_estimated)
        ? "Estimated selected distance"
        : "Selected distance",
      formatDistance(builderDistance(points), units),
    ],
    ["Selected duration", formatDuration(builderDuration(points))],
  ];
  return (
    <dl className="grid gap-3 sm:grid-cols-2">
      {values.map(([label, value]) => (
        <div
          key={label}
          className="rounded-box border border-base-300 bg-base-200 px-4 py-3"
        >
          <dt className="text-xs font-semibold uppercase tracking-wide text-base-content/50">
            {label}
          </dt>
          <dd className="mt-1 text-lg font-semibold">{value}</dd>
        </div>
      ))}
    </dl>
  );
}
