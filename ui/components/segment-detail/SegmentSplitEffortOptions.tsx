import { formatDuration } from "@/lib/activityFormatting";
import { formatDateTime } from "@/lib/dateFormatting";
import type { Attempt } from "@/lib/segmentDetail";
export default function SegmentSplitEffortOptions({
  efforts,
}: {
  efforts: Attempt[];
}) {
  return (
    <>
      {efforts.map((effort) => (
        <option
          key={effort.id}
          value={effort.id}
          disabled={effort.duration_seconds == null}
        >
          {formatDuration(effort.duration_seconds)} · {effort.title} ·{" "}
          {formatDateTime(effort.started_at)}
        </option>
      ))}
    </>
  );
}
