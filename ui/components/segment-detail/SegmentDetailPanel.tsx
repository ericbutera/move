"use client";
import { useApi } from "@/lib/useApi";
import SegmentDetailHeader from "./SegmentDetailHeader";
import SegmentRouteMap from "./SegmentRouteMap";
import SegmentDetailEffortsSection from "./SegmentDetailEffortsSection";
import SegmentDetailComparisonSection from "./SegmentDetailComparisonSection";
export default function SegmentDetailPanel({ id }: { id: string }) {
  const query = useApi().useQuery("get", "/segments/{id}", {
    params: { path: { id } },
  });
  if (query.isPending) return <p role="status">Loading segment…</p>;
  if (query.isError) return <p role="alert">Segment unavailable.</p>;
  return (
    <div className="space-y-6">
      <SegmentDetailHeader segment={query.data} />
      <SegmentRouteMap id={id} />
      <SegmentDetailEffortsSection id={id} />
      <SegmentDetailComparisonSection id={id} />
    </div>
  );
}
