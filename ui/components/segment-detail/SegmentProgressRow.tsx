import Link from "next/link";
import SegmentEffortDate from "./SegmentEffortDate";
import { formatDateTime } from "@/lib/dateFormatting";
import { formatDuration } from "@/lib/activityFormatting";
import { improvementLabel } from "@/lib/segmentYearly";
import { progressPeriod, type ProgressPoint } from "@/lib/segmentProgress";
type Props = { point: ProgressPoint; id: string; grain: string };
export default function SegmentProgressRow({ point, id, grain }: Props) {
  return (
    <tr>
      {grain !== "effort" && (
        <th scope="row">
          {grain === "week"
            ? formatDateTime(point.period)
            : progressPeriod(point.period, grain)}
        </th>
      )}
      <td>
        <Link
          className="link link-hover"
          href={"/segments/" + id + "?efforts=" + point.effort_id}
        >
          {formatDuration(point.duration_seconds)}
        </Link>
      </td>
      {grain !== "effort" && (
        <>
          <td>{improvementLabel(point.improvement_previous_seconds)}</td>
          <td>{improvementLabel(point.improvement_first_seconds)}</td>
        </>
      )}
      <td>
        <Link
          className="link link-hover"
          href={"/activities/" + point.activity_id}
        >
          {point.title}
        </Link>
      </td>
      <SegmentEffortDate startedAt={point.started_at} />
    </tr>
  );
}
