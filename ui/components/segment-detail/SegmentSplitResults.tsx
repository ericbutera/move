"use client";
import { useState } from "react";
import type { SplitAnalysis } from "@/lib/segmentSplits";
import type { SegmentPoint } from "@/lib/segmentDetail";
import SegmentSplitSummary from "./SegmentSplitSummary";
import SegmentSplitChart from "./SegmentSplitChart";
import SegmentSplitTable from "./SegmentSplitTable";
import SegmentSplitMap from "./SegmentSplitMap";
type Props = { data: SplitAnalysis; points: SegmentPoint[] };
export default function SegmentSplitResults({ data, points }: Props) {
  const [selected, select] = useState(1),
    [hovered, hover] = useState<number | null>(null);
  const active = hovered ?? selected;
  if (data.status === "pending")
    return <p role="status">Split results are awaiting calculation.</p>;
  if (data.status !== "ready")
    return (
      <p>
        No complete, continuous timed efforts are available for split analysis.
      </p>
    );
  const controls = { active, hover, select };
  return (
    <>
      <SegmentSplitSummary data={data} />
      <SegmentSplitMap
        points={points}
        count={data.split_count}
        controls={controls}
      />
      {data.selected_status === "ready" && (
        <SegmentSplitChart sections={data.sections} controls={controls} />
      )}
      <SegmentSplitTable
        sections={data.sections}
        count={data.split_count}
        controls={controls}
      />
      <p className="text-sm text-base-content/60">
        Based on {data.effort_count} continuous timed efforts. Choose a ride
        above or use the fastest complete effort.
      </p>
    </>
  );
}
