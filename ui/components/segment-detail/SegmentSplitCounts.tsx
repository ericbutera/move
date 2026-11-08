import { SPLIT_COUNTS, type SplitCount } from "@/lib/segmentSplits";
export default function SegmentSplitCounts({
  value,
  change,
}: {
  value: SplitCount;
  change: (value: SplitCount) => void;
}) {
  return (
    <div className="rounded-box border border-base-300/80 bg-white p-1 text-slate-900 shadow-sm">
      <div className="flex gap-1" role="group" aria-label="Number of splits">
        {SPLIT_COUNTS.map((count) => (
          <button
            key={count}
            type="button"
            className={
              "btn btn-xs " +
              (count === value
                ? "btn-primary border-blue-600 bg-blue-600 text-white hover:bg-blue-700"
                : "btn-ghost text-slate-900")
            }
            aria-pressed={count === value}
            onClick={() => change(count)}
          >
            {count}
          </button>
        ))}
      </div>
    </div>
  );
}
