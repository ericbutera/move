"use client";
import { PROGRESS_RANGES } from "@/lib/segmentProgress";
import type { useSegmentProgress } from "@/lib/useSegmentProgress";
import SegmentProgressPeriodControl from "./SegmentProgressPeriodControl";
type Props = { state: ReturnType<typeof useSegmentProgress> };
export default function SegmentProgressControls({ state }: Props) {
  return (
    <div className="flex flex-wrap items-center justify-between gap-3">
      <div
        className="join max-w-full overflow-x-auto"
        role="group"
        aria-label="Progress time range"
      >
        {PROGRESS_RANGES.map((range) => (
          <button
            key={range.value}
            type="button"
            aria-pressed={range.value === state.range}
            className={
              "join-item btn btn-sm shadow-none " +
              (range.value === state.range ? "btn-primary" : "")
            }
            onClick={() => state.navigate("range", range.value)}
          >
            {range.label}
          </button>
        ))}
      </div>
      <SegmentProgressPeriodControl state={state} />
    </div>
  );
}
