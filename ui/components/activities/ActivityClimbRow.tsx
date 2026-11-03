import { formatDistance, formatElevation } from "@/lib/activityFormatting";
import type { ActivityClimb } from "@/lib/activityAnalysis";

export default function ActivityClimbRow({
  climb,
  index,
}: {
  climb: ActivityClimb;
  index: number;
}) {
  return (
    <tr className="h-10">
      <th scope="row" className="whitespace-nowrap font-semibold">
        Climb {index + 1}
      </th>
      <td>{formatDistance(climb.distance_m)}</td>
      <td>{formatElevation(climb.ascent_m)}</td>
      <td>
        {climb.average_grade_percent == null
          ? "--"
          : `${climb.average_grade_percent.toFixed(1)}%`}
      </td>
    </tr>
  );
}
