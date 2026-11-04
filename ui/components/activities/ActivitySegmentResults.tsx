import type { ReactNode } from "react";
import type { ActivityAnalysis } from "@/lib/activityAnalysis";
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
      {data.matching_error && <p role="alert">{data.matching_error}</p>}
      {!data.matching_ready && !data.matching_error && (
        <p role="status">Matching saved segments…</p>
      )}
      {(data.matching_ready || data.segment_efforts.length > 0) && (
        <ActivitySegmentsTable efforts={data.segment_efforts} />
      )}
      {pagination}
    </>
  );
}
