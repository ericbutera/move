"use client";
import Link from "next/link";
import { usePathname } from "next/navigation";
import type { SegmentEffort } from "@/lib/activityAnalysis";
export default function ActivityEffortSelection({
  effort,
}: {
  effort: SegmentEffort;
}) {
  const path = usePathname();
  if (effort.playback_status !== "ready") return null;
  return (
    <Link
      className="link text-xs"
      href={`${path}?segment=${effort.segment_id}&efforts=${effort.id}#activity-route-map`}
    >
      View on route
    </Link>
  );
}
