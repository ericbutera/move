import type { useSegmentReport } from "@/lib/useSegmentReport";
import SegmentProgress from "../segment-detail/SegmentProgress";
import SegmentProcessingNotice from "../segments/SegmentProcessingNotice";
import QueryFeedback from "../ui/QueryFeedback";
export default function SegmentProgressReport({
  state,
}: {
  state: ReturnType<typeof useSegmentReport>;
}) {
  const { id, query } = state;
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
      <SegmentProgress key={id} id={id} />
    </div>
  );
}
