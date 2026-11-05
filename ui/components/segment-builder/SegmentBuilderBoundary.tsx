import SegmentBuilderPointSteps from "./SegmentBuilderPointSteps";
export type BoundaryProps = {
  label: string;
  tone: string;
  value: number;
  min: number;
  max: number;
  change: (value: number) => void;
};
export default function SegmentBuilderBoundary(props: BoundaryProps) {
  return (
    <div className="rounded-box border border-base-300 bg-base-200 p-4">
      <div className="flex items-center justify-between gap-4">
        <span className="flex items-center gap-2 font-semibold">
          <span className={"size-2.5 rounded-full " + props.tone} />
          {props.label}
        </span>
        <SegmentBuilderPointSteps {...props} />
      </div>
      <label className="mt-4 flex items-center gap-3">
        <span className="sr-only">{props.label}</span>
        <input
          type="range"
          className="range range-sm"
          min={props.min}
          max={props.max}
          step={1}
          value={props.value}
          onChange={(event) => props.change(Number(event.target.value))}
        />
        <output className="min-w-10 text-right tabular-nums">
          {props.value + 1}
        </output>
      </label>
    </div>
  );
}
