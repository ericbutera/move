import {
  formatDistance,
  formatDuration,
  formatElevation,
} from "@/lib/activityFormatting";
import type { SegmentEffort } from "@/lib/activityAnalysis";

export default function ActivitySegmentRow({
  effort,
}: {
  effort: SegmentEffort;
}) {
  return (
    <tr className="h-10">
      <th scope="row" className="whitespace-nowrap font-semibold">
        {effort.title}
      </th>
      <td>{formatDuration(effort.duration_seconds)}</td>
      <td>{formatDistance(effort.distance_m)}</td>
      <td>{formatElevation(effort.ascent_m)}</td>
      <td>{effort.overall_rank == null ? "--" : `#${effort.overall_rank}`}</td>
      <td>
        {effort.personal_rank == null ? "--" : `#${effort.personal_rank}`}
      </td>
    </tr>
  );
}
