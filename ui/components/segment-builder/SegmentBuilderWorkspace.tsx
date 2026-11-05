"use client";
import Link from "next/link";
import type { BuilderSource } from "@/lib/segmentBuilder";
import { useSegmentBuilderDraft } from "@/lib/useSegmentBuilderDraft";
import AppCard from "../ui/AppCard";
import SegmentBuilderSelection from "./SegmentBuilderSelection";
import SegmentBuilderStats from "./SegmentBuilderStats";
import SegmentBuilderMap from "./SegmentBuilderMap";
import SegmentBuilderSave from "./SegmentBuilderSave";
export default function SegmentBuilderWorkspace({
  source,
}: {
  source: BuilderSource;
}) {
  const draft = useSegmentBuilderDraft(source);
  return (
    <AppCard bodyClassName="gap-6">
      <div>
        <Link
          className="link link-hover text-lg font-semibold"
          href={"/activities/" + source.activity_id}
        >
          {source.title}
        </Link>
        <p className="text-sm text-base-content/70">
          Continuous route part {source.page} of {source.total_parts}. Choose
          both endpoints within this part.
        </p>
      </div>
      {source.edit && (
        <p className="text-sm text-base-content/70">
          Saving replaces this segment’s route and recalculates its results. Its
          link and starred setting stay with the segment.
        </p>
      )}
      <SegmentBuilderSelection source={source} draft={draft} />
      <SegmentBuilderStats points={draft.points} />
      <SegmentBuilderMap points={source.points} selected={draft.points} />
      <SegmentBuilderSave draft={draft} />
    </AppCard>
  );
}
