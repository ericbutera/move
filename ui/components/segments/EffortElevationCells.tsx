"use client";

import { formatElevation, formatGrade } from "@/lib/activityFormatting";
import { useUnitSystem } from "@/lib/unitPreferences";

type Props = { ascent: number | null; grade: number | null };

export default function EffortElevationCells({ ascent, grade }: Props) {
  const units = useUnitSystem();
  return (
    <>
      <td title="Ascent from recorded heights; unavailable if height coverage is incomplete">
        {formatElevation(ascent, units)}
      </td>
      <td title="Net rise divided by distance, using recorded heights">
        {formatGrade(grade)}
      </td>
    </>
  );
}
