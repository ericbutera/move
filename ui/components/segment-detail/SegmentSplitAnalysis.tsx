"use client";
import { useSegmentSplits } from "@/lib/useSegmentSplits";
import SegmentSplitEffortPicker from "./SegmentSplitEffortPicker";
import SegmentSplitErrors from "./SegmentSplitErrors";
import SegmentSplitCounts from "./SegmentSplitCounts";
import SegmentSplitResults from "./SegmentSplitResults";
export default function SegmentSplitAnalysis({ id }: { id: string }) {
  const { query, route, count, setCount } = useSegmentSplits(id);
  return (
    <>
      <div className="grid gap-3 sm:grid-cols-[minmax(0,1fr)_auto] sm:items-start">
        <SegmentSplitEffortPicker id={id} selected={query.data?.selected} />
        <div className="sm:pt-7">
          <SegmentSplitCounts value={count} change={setCount} />
        </div>
      </div>
      {query.isPending && <p role="status">Loading split analysis…</p>}
      <SegmentSplitErrors query={query} route={route} />
      {query.data && (
        <SegmentSplitResults
          key={count}
          data={query.data}
          points={route.data ?? []}
        />
      )}
    </>
  );
}
