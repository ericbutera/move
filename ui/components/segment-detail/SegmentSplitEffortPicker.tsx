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
    <div>
      <SegmentSplitRideSelect
        value={state.value}
        efforts={state.efforts}
        selectedTitle={selected?.title}
        activityId={selected?.activity_id}
        change={state.select}
        filter={<YearFilter value={state.year} change={state.filter} />}
      />
      {state.query.isError && (
        <QueryFeedback
          query={state.query}
          pendingLabel=""
          errorLabel="Rides could not be loaded."
        />
      )}
    </div>
  );
}
