"use client";
import { useUnitSystem } from "@/lib/unitPreferences";
import {
  formatDistance,
  formatDuration,
  formatElevation,
  formatGrade,
} from "@/lib/activityFormatting";
import type { SegmentEffort } from "@/lib/activityAnalysis";

export default function ActivityEffortFacts({
  effort,
}: {
  effort: SegmentEffort;
}) {
  const units = useUnitSystem();
  const facts = [
    ["Time", formatDuration(effort.duration_seconds)],
    ["Distance", formatDistance(effort.distance_m, units)],
    ["Ascent", formatElevation(effort.ascent_m, units)],
    ["Grade", formatGrade(effort.average_grade_percent)],
    ["Rank", effort.overall_rank == null ? "—" : `#${effort.overall_rank}`],
    [
      "Personal rank",
      effort.personal_rank == null ? "—" : `#${effort.personal_rank}`,
    ],
  ];
  return (
    <dl className="mb-3 flex flex-wrap gap-2">
      {facts.map(([label, value]) => (
        <div key={label} className="badge badge-outline gap-1">
          <dt>{label}</dt>
          <dd>{value}</dd>
        </div>
      ))}
    </dl>
  );
}
