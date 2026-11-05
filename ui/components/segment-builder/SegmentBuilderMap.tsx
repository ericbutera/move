"use client";
import dynamic from "next/dynamic";
import type { BuilderPoint } from "@/lib/segmentBuilder";
const Canvas = dynamic(() => import("./SegmentBuilderMapCanvas"), {
  ssr: false,
  loading: () => <p role="status">Loading map…</p>,
});
export default function SegmentBuilderMap(props: {
  points: BuilderPoint[];
  selected: BuilderPoint[];
}) {
  return <Canvas {...props} />;
}
