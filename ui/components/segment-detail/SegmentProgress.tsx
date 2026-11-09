"use client";
import { useSegmentProgress } from "@/lib/useSegmentProgress";
import QueryFeedback from "../ui/QueryFeedback";
import SegmentProgressControls from "./SegmentProgressControls";
import SegmentProgressResults from "./SegmentProgressResults";
export default function SegmentProgress({ id }: { id: string }) {
  const state = useSegmentProgress(id);
  return (
    <div className="space-y-5" aria-busy={state.query.isFetching}>
      <SegmentProgressControls state={state} />
      {state.query.isError && (
        <QueryFeedback
          query={state.query}
          pendingLabel=""
          errorLabel="Progress could not be loaded."
        />
      )}
      <SegmentProgressResults state={state} id={id} />
    </div>
  );
}
