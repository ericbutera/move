"use client";
import type { SegmentGroup } from "@/lib/activitySegments";
import { useActivitySegmentRuns } from "@/lib/useActivitySegments";
import QueryFeedback from "../ui/QueryFeedback";
import { isTransientApiError } from "@/lib/apiErrors";
import ActivitySegmentFacts from "./ActivitySegmentFacts";
import ActivityRunChart from "./ActivityRunChart";
import Pagination from "../ui/Pagination";
type Props = {
  id: string;
  recordingID: string;
  group: SegmentGroup;
  color: string;
};
export default function ActivitySegmentRuns(props: Props) {
  const { id, recordingID, group, color } = props;
  const { query, page, setPage } = useActivitySegmentRuns(
    id,
    group.segment_id,
    recordingID,
  );
  return (
    <div className="space-y-3 pb-4">
      <ActivitySegmentFacts group={group} />
      <QueryFeedback
        query={query}
        pendingLabel="Loading runs…"
        errorLabel={
          query.data && isTransientApiError(query.error)
            ? "Could not refresh runs. Showing last loaded results."
            : "Activity runs could not be loaded."
        }
      />
      {query.data && (!query.isError || isTransientApiError(query.error)) && (
        <>
          <ActivityRunChart
            data={query.data}
            color={color}
            bestEffortID={group.best_effort_id}
          />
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
