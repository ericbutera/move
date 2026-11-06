import Link from "next/link";
import type { Attempt } from "@/lib/segmentDetail";
import { formatDuration } from "@/lib/activityFormatting";
import DataGrid from "../ui/DataGrid";
import OverallRank from "../segments/OverallRank";
import SegmentEffortDate from "./SegmentEffortDate";

export default function SegmentOverallTable({
  efforts,
}: {
  efforts: Attempt[];
}) {
  return (
    <DataGrid
      label="Global segment leaderboard"
      columns={["Overall", "Rider", "Time", "Date"]}
    >
      {efforts.map((effort) => (
        <tr key={effort.id}>
          <td>
            <OverallRank rank={effort.overall_rank} />
          </td>
          <td>
            {effort.athlete_name}
            {effort.is_owner && (
              <span className="ml-2 badge badge-ghost badge-xs">You</span>
            )}
          </td>
          <td>
            {effort.is_owner ? (
              <Link href={`/activities/${effort.activity_id}`}>
                {formatDuration(effort.duration_seconds)}
              </Link>
            ) : (
              formatDuration(effort.duration_seconds)
            )}
          </td>
          <SegmentEffortDate startedAt={effort.started_at} />
        </tr>
      ))}
    </DataGrid>
  );
}
