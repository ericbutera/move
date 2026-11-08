"use client";
import QueryFeedback from "../ui/QueryFeedback";
import type { useSegmentReport } from "@/lib/useSegmentReport";
import type { SegmentReportKind } from "@/lib/segmentReports";
import SegmentSplitAnalysis from "../segment-detail/SegmentSplitAnalysis";
import SegmentYearlyBests from "../segment-detail/SegmentYearlyBests";
import SegmentProcessingNotice from "../segments/SegmentProcessingNotice";
export default function SegmentReportResults({
  state,
  kind,
}: {
  state: ReturnType<typeof useSegmentReport>;
  kind: SegmentReportKind;
}) {
  const { id, query } = state;
  if (!id)
    return state.list.query.isPending ||
      state.list.query.isError ||
      state.list.query.hasNextPage ? null : (
      <p>No segments with timed efforts are available.</p>
    );
  const feedback = (
    <QueryFeedback
      query={query}
      pendingLabel="Loading selected segment…"
      errorLabel="Segment unavailable."
    />
  );
  if (!query.data) return feedback;
  return (
    <>
      {feedback}
      <h2 className="text-lg font-semibold">{query.data.title}</h2>
      <SegmentProcessingNotice segment={query.data} />
      {kind === "analysis" ? (
        <SegmentSplitAnalysis key={id} id={id} />
      ) : (
        <SegmentYearlyBests key={id} id={id} />
      )}
    </>
  );
}
