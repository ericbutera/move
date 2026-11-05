"use client";
import AppCard from "../ui/AppCard";
import SegmentHeaderFacts from "./SegmentHeaderFacts";
import SegmentHeaderActions from "./SegmentHeaderActions";
import SegmentPersonalBest from "./SegmentPersonalBest";
import SegmentProcessingNotice from "../segments/SegmentProcessingNotice";
import type { Segment } from "@/lib/segments";

export default function SegmentDetailHeader({ segment }: { segment: Segment }) {
  return (
    <AppCard as="section" bodyClassName="gap-6">
      <div className="flex flex-col gap-6 lg:flex-row lg:items-start lg:justify-between">
        <div className="min-w-0 flex-1">
          <h1 className="text-4xl font-semibold tracking-tight">
            {segment.title}
          </h1>
          <SegmentHeaderFacts segment={segment} />
          <SegmentProcessingNotice segment={segment} />
        </div>
        <div className="flex min-w-0 flex-col gap-3 sm:items-end lg:min-w-[16rem]">
          <SegmentHeaderActions segment={segment} />
          <SegmentPersonalBest statistics={segment.statistics} />
        </div>
      </div>
    </AppCard>
  );
}
