"use client";
import { useSegmentSplits } from "@/lib/useSegmentSplits";
import SegmentSplitErrors from "./SegmentSplitErrors";
import SegmentSplitCounts from "./SegmentSplitCounts";
import AppCard from "../ui/AppCard";
import CardHeader from "../ui/CardHeader";
import SegmentSplitResults from "./SegmentSplitResults";
export default function SegmentSplitAnalysis({ id }: { id: string }) {
  const { query, route, count, setCount } = useSegmentSplits(id);
  return (
    <AppCard as="section" aria-label="Split analysis" bodyClassName="gap-4">
      <CardHeader
        title="Split analysis"
        description="Compare equal-distance sections and your theoretical best."
      />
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
    </AppCard>
  );
}
