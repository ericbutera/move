"use client";
import { useSegmentSplits } from "@/lib/useSegmentSplits";
import SegmentSplitEffortPicker from "./SegmentSplitEffortPicker";
import SegmentSplitErrors from "./SegmentSplitErrors";
import SegmentSplitResults from "./SegmentSplitResults";
export default function SegmentSplitAnalysis({ id }: { id: string }) {
  const { query, route, count, setCount } = useSegmentSplits(id);
  return (
    <div className="space-y-5" aria-busy={query.isFetching}>
      <SegmentSplitEffortPicker
        id={id}
        selected={query.isPlaceholderData ? undefined : query.data?.selected}
      />
      <SegmentSplitErrors query={query} route={route} />
      <SegmentSplitResults
        data={query.data}
        points={route.data ?? []}
        count={count}
        change={setCount}
        routePending={route.isPending}
      />
    </div>
  );
}
