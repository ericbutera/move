"use client";

import { useUnitSystem } from "@/lib/unitPreferences";

import Link from "next/link";
import AppCard from "../ui/AppCard";
import SegmentStatistics from "../segments/SegmentStatistics";
import { formatDistance } from "@/lib/activityFormatting";
import type { Segment } from "@/lib/segments";
export default function SegmentDetailHeader({ segment }: { segment: Segment }) {
  const units = useUnitSystem();
  return (
    <AppCard as="section">
      <Link href="/segments" className="link">
        ← Segments
      </Link>
      <h1 className="mt-3 text-3xl font-semibold">{segment.title}</h1>
      <div className="mt-3 flex gap-3">
        <span className="badge badge-outline uppercase">{segment.mode}</span>
        <span>{formatDistance(segment.distance_meters, units)}</span>
      </div>
      <div className="mt-3">
        <SegmentStatistics statistics={segment.statistics} />
      </div>
    </AppCard>
  );
}
