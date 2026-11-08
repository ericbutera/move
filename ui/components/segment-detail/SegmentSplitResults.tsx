"use client";
import { useState } from "react";
import type { SplitAnalysis, SplitCount } from "@/lib/segmentSplits";
import type { SegmentPoint } from "@/lib/segmentDetail";
import SegmentSplitSummary from "./SegmentSplitSummary";
import SegmentSplitDetails from "./SegmentSplitDetails";
import SegmentSplitMap from "./SegmentSplitMap";
import SegmentSplitCounts from "./SegmentSplitCounts";
type Props = {
  data?: SplitAnalysis;
  points: SegmentPoint[];
  count: SplitCount;
  change: (count: SplitCount) => void;
  routePending?: boolean;
};
export default function SegmentSplitResults({
  data,
  points,
  count,
  change,
  routePending,
}: Props) {
  const [selected, select] = useState(1),
    [hovered, hover] = useState<number | null>(null);
  const displayCount = data?.split_count ?? count;
  const controls = {
    active: Math.min(hovered ?? selected, displayCount),
    hover,
    select,
  };
  return (
    <div className="space-y-5">
      <SegmentSplitSummary data={data} />
      <SegmentSplitMap
        loading={routePending}
        points={points}
        count={displayCount}
        controls={controls}
      >
        <SegmentSplitCounts value={count} change={change} />
      </SegmentSplitMap>
      <SegmentSplitDetails
        data={data}
        count={displayCount}
        controls={controls}
      />
    </div>
  );
}
