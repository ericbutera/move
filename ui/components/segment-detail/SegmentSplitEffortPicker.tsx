"use client";
import { useSegmentRideChoices } from "@/lib/useSegmentRideChoices";
import type { SplitAnalysis } from "@/lib/segmentSplits";
import SegmentSplitRideSelect from "./SegmentSplitRideSelect";
import QueryFeedback from "../ui/QueryFeedback";
import YearFilter from "../ui/YearFilter";
export default function SegmentSplitEffortPicker({
  id,
  selected,
}: {
  id: string;
  selected?: SplitAnalysis["selected"];
}) {
  const state = useSegmentRideChoices(id);
  return (
    <div className="space-y-2">
      <SegmentSplitRideSelect
        value={state.value}
        efforts={state.efforts}
        selectedTitle={selected?.title}
        change={state.select}
        filter={<YearFilter value={state.year} change={state.filter} />}
      />
      <QueryFeedback
        query={state.query}
        pendingLabel="Loading rides…"
        errorLabel="Rides could not be loaded."
      />
      {state.query.isFetchingNextPage && (
        <p role="status">Loading more rides…</p>
      )}
      {state.query.isSuccess && !state.efforts.length && (
        <p>No rides {state.year ? "in " + state.year : "available"}.</p>
      )}
    </div>
  );
}
