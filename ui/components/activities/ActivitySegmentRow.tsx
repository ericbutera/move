"use client";

import { useUnitSystem } from "@/lib/unitPreferences";

import Link from "next/link";
import EffortElevationCells from "@/components/segments/EffortElevationCells";
import ActivityEffortSelection from "./ActivityEffortSelection";
import { formatDistance, formatDuration } from "@/lib/activityFormatting";
import type { SegmentEffort } from "@/lib/activityAnalysis";

export default function ActivitySegmentRow({
  effort,
}: {
  effort: SegmentEffort;
}) {
  const units = useUnitSystem();
  return (
    <tr className="h-10">
      <th scope="row" className="whitespace-nowrap font-semibold">
        <Link
          className="link"
          href={
            effort.playback_status === "ready"
              ? `/segments/${effort.segment_id}?efforts=${effort.id}`
              : `/segments/${effort.segment_id}`
          }
        >
          {effort.title}
        </Link>
        <div>
          <ActivityEffortSelection effort={effort} />
        </div>
      </th>
      <td>{formatDuration(effort.duration_seconds)}</td>
      <td>{formatDistance(effort.distance_m, units)}</td>
      <EffortElevationCells
        ascent={effort.ascent_m}
        grade={effort.average_grade_percent}
      />
      <td>{effort.overall_rank == null ? "--" : `#${effort.overall_rank}`}</td>
      <td>
        {effort.personal_rank == null ? "--" : `#${effort.personal_rank}`}
      </td>
    </tr>
  );
}
