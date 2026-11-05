"use client";
import { useSegment } from "@/lib/useSegment";
import SegmentSplitAnalysis from "./SegmentSplitAnalysis";
import SegmentYearlyBests from "./SegmentYearlyBests";
import SegmentDetailHeader from "./SegmentDetailHeader";
import SegmentDetailEffortsSection from "./SegmentDetailEffortsSection";
import SegmentDetailComparisonSection from "./SegmentDetailComparisonSection";
export default function SegmentDetailPanel({ id }: { id: string }) {
  const query = useSegment(id);
  if (query.isPending) return <p role="status">Loading segment…</p>;
  if (query.isError) return <p role="alert">Segment unavailable.</p>;
  return (
    <div className="space-y-6">
      <SegmentDetailHeader segment={query.data} />
      <SegmentDetailEffortsSection id={id} />
      <SegmentDetailComparisonSection id={id} />
      <SegmentSplitAnalysis key={id + "-splits"} id={id} />
      <SegmentYearlyBests key={id} id={id} />
    </div>
  );
}
