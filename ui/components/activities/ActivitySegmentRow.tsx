"use client";
import { useState } from "react";
import type { SegmentGroup } from "@/lib/activitySegments";
import ActivitySegmentHeading from "./ActivitySegmentHeading";
import ActivitySegmentRuns from "./ActivitySegmentRuns";
type Props = {
  id: string;
  recordingID: string;
  group: SegmentGroup;
  color: string;
};
export default function ActivitySegmentRow(props: Props) {
  const [expanded, setExpanded] = useState(props.group.starred);
  const { group, color } = props;
  return (
    <li
      className="list-row block px-0 py-0"
      id={`activity-segment-${group.segment_id}`}
    >
      <details
        className="collapse collapse-arrow"
        open={expanded}
        onToggle={(event) => setExpanded(event.currentTarget.open)}
      >
        <summary className="collapse-title grid grid-cols-1 items-center gap-2 px-0 py-3 pr-8">
          <ActivitySegmentHeading group={group} color={color} />
        </summary>
        <div className="collapse-content px-0">
          {expanded && <ActivitySegmentRuns {...props} />}
        </div>
      </details>
    </li>
  );
}
