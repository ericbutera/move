"use client";
import type { Segment } from "@/lib/segments";
import SegmentManagementCell from "../segments/SegmentManagementCell";
export default function SegmentHeaderActions({
  segment,
}: {
  segment: Segment;
}) {
  return <SegmentManagementCell segment={segment} />;
}
