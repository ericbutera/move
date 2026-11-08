"use client";
import dynamic from "next/dynamic";
import type { ReactNode } from "react";
import type { SegmentPoint } from "@/lib/segmentDetail";
import type { SplitControls } from "@/lib/segmentSplits";
const Canvas = dynamic(() => import("./SegmentSplitMapCanvas"), { ssr: false });
export default function SegmentSplitMap({
  children,
  loading,
  ...props
}: {
  points: SegmentPoint[];
  count: number;
  controls: SplitControls;
  children: ReactNode;
  loading?: boolean;
}) {
  return (
    <div className="relative h-96 overflow-hidden rounded-box border border-base-300 bg-base-200">
      {props.points.length >= 2 && <Canvas {...props} />}
      {!loading && props.points.length < 2 && (
        <p className="grid h-full place-items-center" role="status">
          Segment route is unavailable.
        </p>
      )}
      <div className="absolute bottom-3 right-3 z-10">{children}</div>
    </div>
  );
}
