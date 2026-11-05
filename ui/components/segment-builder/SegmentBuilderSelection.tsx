import type { BuilderSource } from "@/lib/segmentBuilder";
import type { useSegmentBuilderDraft } from "@/lib/useSegmentBuilderDraft";
import CardHeader from "../ui/CardHeader";
import SegmentBuilderControls from "./SegmentBuilderControls";
export type SelectionProps = {
  source: BuilderSource;
  draft: ReturnType<typeof useSegmentBuilderDraft>;
};
export default function SegmentBuilderSelection({
  source,
  draft,
}: SelectionProps) {
  return (
    <div className="rounded-box border border-base-300 bg-base-200 p-4">
      <CardHeader
        title="Route crop"
        description="Drag the start and end sliders, then use the arrows for point-level adjustments."
        actions={
          <span className="badge badge-outline">
            {draft.points.length} selected points
          </span>
        }
      />
      <SegmentBuilderControls source={source} draft={draft} />
    </div>
  );
}
