"use client";
import type { useSegmentReport } from "@/lib/useSegmentReport";
import QueryFeedback from "../ui/QueryFeedback";
import SegmentReportSelect from "./SegmentReportSelect";
export default function SegmentReportPicker({
  state,
}: {
  state: ReturnType<typeof useSegmentReport>;
}) {
  return (
    <div className="space-y-3">
      <SegmentReportSelect state={state} />
      <QueryFeedback
        query={state.list.query}
        pendingLabel="Loading segments…"
        errorLabel="Segments could not be loaded."
      />
      {state.list.query.isFetchingNextPage && (
        <p role="status">Loading more segments…</p>
      )}
    </div>
  );
}
