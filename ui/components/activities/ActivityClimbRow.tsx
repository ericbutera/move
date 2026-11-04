"use client";

import Link from "next/link";
import { useUnitSystem } from "@/lib/unitPreferences";

import {
  formatDistance,
  formatElevation,
  formatGrade,
} from "@/lib/activityFormatting";
import type { ActivityClimb } from "@/lib/activityAnalysis";

export default function ActivityClimbRow({ climb }: { climb: ActivityClimb }) {
  const units = useUnitSystem();
  return (
    <tr className="h-10">
      <th scope="row" className="whitespace-nowrap font-semibold">
        <Link
          className="link"
          href={`/activities/${climb.activity_id}?climb=${climb.id}#activity-route-map`}
        >
          Climb {climb.sequence}
        </Link>
      </th>
      <td>{formatDistance(climb.distance_m, units)}</td>
      <td>{formatElevation(climb.ascent_m, units)}</td>
      <td>{formatGrade(climb.average_grade_percent)}</td>
    </tr>
  );
}
