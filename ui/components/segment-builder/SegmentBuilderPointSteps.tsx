import type { BoundaryProps } from "./SegmentBuilderBoundary";
export default function SegmentBuilderPointSteps(props: BoundaryProps) {
  return (
    <div className="join">
      <button
        type="button"
        className="join-item btn btn-sm btn-square btn-ghost"
        disabled={props.value <= props.min}
        aria-label={"Move " + props.label.toLowerCase() + " backward one point"}
        onClick={() => props.change(props.value - 1)}
      >
        ←
      </button>
      <button
        type="button"
        className="join-item btn btn-sm btn-square btn-ghost"
        disabled={props.value >= props.max}
        aria-label={"Move " + props.label.toLowerCase() + " forward one point"}
        onClick={() => props.change(props.value + 1)}
      >
        →
      </button>
    </div>
  );
}
