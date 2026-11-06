import type { SegmentGroups } from "@/lib/activitySegments";
import { segmentColors } from "@/lib/activitySegments";
import ActivitySegmentRow from "./ActivitySegmentRow";
export default function ActivitySegmentsTable({
  id,
  data,
}: {
  id: string;
  data: SegmentGroups;
}) {
  if (!data.groups.length)
    return data.status === "empty" ? (
      <p className="text-sm text-base-content/60">No matched segments.</p>
    ) : null;
  return (
    <ul
      className="list overflow-hidden bg-base-100"
      aria-label="Matched segments"
    >
      {data.groups.map((group, index) => (
        <ActivitySegmentRow
          key={`${data.recording_id}:${group.segment_id}:${group.starred}`}
          id={id}
          recordingID={data.recording_id}
          group={group}
          color={
            segmentColors[
              ((data.page - 1) * data.per_page + index) % segmentColors.length
            ]
          }
        />
      ))}
    </ul>
  );
}
