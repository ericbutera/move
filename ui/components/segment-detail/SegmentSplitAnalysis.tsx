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
      <SegmentSplitEffortPicker id={id} selected={query.data?.selected} />
      <SegmentSplitCounts value={count} change={setCount} />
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
