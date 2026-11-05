"use client";
import dynamic from "next/dynamic";
import type { SegmentPoint } from "@/lib/segmentDetail";
import type { SplitControls } from "@/lib/segmentSplits";
const Canvas = dynamic(() => import("./SegmentSplitMapCanvas"), { ssr: false });
export default function SegmentSplitMap(props: {
  points: SegmentPoint[];
  count: number;
  controls: SplitControls;
}) {
  if (props.points.length < 2)
    return <p role="status">Segment route is unavailable.</p>;
  return <Canvas {...props} />;
}
