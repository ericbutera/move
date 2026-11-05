import Link from "next/link";
import { formatDateTime } from "@/lib/dateFormatting";
import { formatDuration } from "@/lib/activityFormatting";
import { improvementLabel, type YearlyBest } from "@/lib/segmentYearly";
export default function SegmentYearlyRow({
  best,
  segmentID,
}: {
  best: YearlyBest;
  segmentID: string;
}) {
  return (
    <tr>
      <th scope="row">{best.year}</th>
      <td>
        <Link
          className="link link-hover"
          href={"/segments/" + segmentID + "?efforts=" + best.effort_id}
        >
          {formatDuration(best.duration_seconds)}
        </Link>
      </td>
      <td>{improvementLabel(best.improvement_previous_seconds)}</td>
      <td>{improvementLabel(best.improvement_first_seconds)}</td>
      <td>
        <Link
          className="link link-hover"
          href={"/activities/" + best.activity_id}
        >
          {best.title}
        </Link>
        <time
          className="block text-xs text-base-content/60"
          dateTime={best.started_at}
        >
          {formatDateTime(best.started_at)}
        </time>
      </td>
    </tr>
  );
}
