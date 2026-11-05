"use client";
import type { ActivityAnalysis } from "@/lib/activityAnalysis";
import { useActivitySegments } from "@/lib/useActivitySegments";
import ActivityOutputStatus from "./ActivityOutputStatus";
import ActivitySegmentsTable from "./ActivitySegmentsTable";
import ActivityAnalysisError from "./ActivityAnalysisError";
import QueryFeedback from "../ui/QueryFeedback";
import { isTransientApiError } from "@/lib/apiErrors";
import Pagination from "../ui/Pagination";
type Props = { id: string; data: ActivityAnalysis };
export default function ActivitySegmentResults({ id, data }: Props) {
  const { query, page, setPage } = useActivitySegments(id, data.recording_id);
  if (query.isPending) return <p role="status">Loading matched segments…</p>;
  if (!query.data || (query.isError && !isTransientApiError(query.error)))
    return <ActivityAnalysisError onRetry={() => void query.refetch()} />;
  return (
    <>
      <QueryFeedback
        query={query}
        pendingLabel="Loading matched segments…"
        errorLabel="Could not refresh matched segments. Showing last loaded results."
      />
      <ActivityOutputStatus
        status={query.data.status}
        label="Segment matching"
        error={query.data.error}
      />
      {query.data.status !== "failed" && (
        <ActivityOutputStatus
          status={data.status.effort_views}
          label="Effort playback"
          error={data.matching_error}
        />
      )}
      <ActivitySegmentsTable id={id} data={query.data} />
      <Pagination
        page={page}
        perPage={query.data.per_page}
        total={query.data.total}
        onPageChange={setPage}
      />
    </>
  );
}
