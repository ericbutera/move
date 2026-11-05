"use client";
import type { SegmentGroup } from "@/lib/activitySegments";
import { useActivitySegmentRuns } from "@/lib/useActivitySegments";
import ActivityAnalysisError from "./ActivityAnalysisError";
import ActivitySegmentFacts from "./ActivitySegmentFacts";
import ActivityRunChart from "./ActivityRunChart";
import Pagination from "../ui/Pagination";
type Props = {
  id: string;
  recordingID: string;
  group: SegmentGroup;
  color: string;
};
export default function ActivitySegmentRuns({
  id,
  recordingID,
  group,
  color,
}: Props) {
  const { query, page, setPage } = useActivitySegmentRuns(
    id,
    group.segment_id,
    recordingID,
  );
  return (
    <div className="space-y-3 pb-4">
      <ActivitySegmentFacts group={group} />
      {query.isPending && <p role="status">Loading runs…</p>}
      {query.isError && (
        <ActivityAnalysisError onRetry={() => void query.refetch()} />
      )}
      {query.data && (
        <>
          <ActivityRunChart data={query.data} color={color} />
          <Pagination
            page={page}
            perPage={query.data.per_page}
            total={query.data.total}
            onPageChange={setPage}
          />
        </>
      )}
    </div>
  );
}
