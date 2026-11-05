"use client";
import { splitLabel, type SplitControls } from "@/lib/segmentSplits";
type Props = {
  section: { number: number };
  count: number;
  controls: SplitControls;
};
export default function SegmentSplitSelector({
  section,
  count,
  controls,
}: Props) {
  return (
    <button
      className="btn btn-ghost btn-sm"
      aria-pressed={controls.active === section.number}
      onClick={() => controls.select(section.number)}
      onFocus={() => controls.hover(section.number)}
      onBlur={() => controls.hover(null)}
    >
      S{section.number}{" "}
      <span className="text-xs font-normal">
        {splitLabel(section.number, count)}
      </span>
    </button>
  );
}
