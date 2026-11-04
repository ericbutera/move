"use client";

import { useUnitSystem } from "@/lib/unitPreferences";

import {
  formatDistance,
  formatElevation,
  formatGrade,
} from "@/lib/activityFormatting";
import type { ActivityClimb } from "@/lib/activityAnalysis";

export default function ActivityClimbRow({
  climb,
  index,
}: {
  climb: ActivityClimb;
  index: number;
}) {
  const units = useUnitSystem();
  return (
    <tr className="h-10">
      <th scope="row" className="whitespace-nowrap font-semibold">
        Climb {index + 1}
      </th>
      <td>{formatDistance(climb.distance_m, units)}</td>
      <td>{formatElevation(climb.ascent_m, units)}</td>
      <td>{formatGrade(climb.average_grade_percent)}</td>
    </tr>
  );
}
