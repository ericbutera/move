import type { SelectionProps } from "./SegmentBuilderSelection";
import SegmentBuilderBoundary from "./SegmentBuilderBoundary";
export default function SegmentBuilderControls({
  source,
  draft,
}: SelectionProps) {
  return (
    <div className="mt-4 grid gap-4 md:grid-cols-2">
      <SegmentBuilderBoundary
        label="Start point"
        tone="bg-success"
        value={draft.selection.start}
        min={0}
        max={draft.selection.end - 1}
        change={(value) => draft.move("start", value)}
      />
      <SegmentBuilderBoundary
        label="End point"
        tone="bg-error"
        value={draft.selection.end}
        min={draft.selection.start + 1}
        max={source.points.length - 1}
        change={(value) => draft.move("end", value)}
      />
    </div>
  );
}
