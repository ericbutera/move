import type { ReactNode } from "react";
import {
  analysisCompleted,
  type ActivityAnalysis,
} from "@/lib/activityAnalysis";
import ActivityOutputStatus from "./ActivityOutputStatus";
import ActivitySegmentsTable from "./ActivitySegmentsTable";

export default function ActivitySegmentResults({
  data,
  pagination,
}: {
  data: ActivityAnalysis;
  pagination?: ReactNode;
}) {
  return (
    <>
      <ActivityOutputStatus
        status={data.status.segments}
        label="Segment matching"
        error={data.matching_error}
      />
      {data.status.segments !== "failed" && (
        <ActivityOutputStatus
          status={data.status.effort_views}
          label="Effort playback"
          error={data.matching_error}
        />
      )}
      {(analysisCompleted(data.status.segments) ||
        data.segment_efforts.length > 0) && (
        <ActivitySegmentsTable efforts={data.segment_efforts} />
      )}
      {pagination}
    </>
  );
}
