import type { useSegmentReport } from "@/lib/useSegmentReport";
import SegmentSplitAnalysis from "../segment-detail/SegmentSplitAnalysis";
import SegmentProcessingNotice from "../segments/SegmentProcessingNotice";
import QueryFeedback from "../ui/QueryFeedback";
export default function SegmentAnalysisReport({
  state,
}: {
  state: ReturnType<typeof useSegmentReport>;
}) {
  const { id, query } = state;
  const empty =
    !id && !state.list.query.isPending && !state.list.query.hasNextPage;
  return (
    <div className="space-y-5">
      {query.data && <SegmentProcessingNotice segment={query.data} />}
      {query.isError && (
        <QueryFeedback
          query={query}
          pendingLabel=""
          errorLabel="Segment unavailable."
        />
      )}
      {empty && <p>No segments with timed efforts are available.</p>}
      <SegmentSplitAnalysis key={id} id={id} />
    </div>
  );
}
