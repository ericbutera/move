import { SPLIT_COUNTS, type SplitCount } from "@/lib/segmentSplits";
export default function SegmentSplitCounts({
  value,
  change,
}: {
  value: SplitCount;
  change: (value: SplitCount) => void;
}) {
  return (
    <div className="join" aria-label="Number of splits">
      {SPLIT_COUNTS.map((count) => (
        <button
          key={count}
          className={
            "join-item btn btn-sm " +
            (count === value ? "btn-primary" : "btn-ghost")
          }
          aria-pressed={count === value}
          onClick={() => change(count)}
        >
          {count}
        </button>
      ))}
    </div>
  );
}
