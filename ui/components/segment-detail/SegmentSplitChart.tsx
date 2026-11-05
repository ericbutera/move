"use client";
import type { SplitSection, SplitControls } from "@/lib/segmentSplits";
import SegmentSplitPlot from "./SegmentSplitPlot";
type Props = { sections: SplitSection[]; controls: SplitControls };
export default function SegmentSplitChart(props: Props) {
  return (
    <div
      className="h-72 w-full"
      role="img"
      aria-label="Time available in each split"
    >
      <SegmentSplitPlot {...props} />
    </div>
  );
}
