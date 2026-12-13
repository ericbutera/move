"use client";

import {
  effortDateBounds,
  SEGMENT_EFFORT_DATE_PRESETS,
  type EffortDateRange,
} from "@/lib/segmentEffortDateRange";

export default function SegmentEffortDatePresets({
  from,
  to,
  change,
}: EffortDateRange & { change: (range: EffortDateRange) => void }) {
  const now = new Date();
  return (
    <div className="join" role="group" aria-label="Current date ranges (UTC)">
      {SEGMENT_EFFORT_DATE_PRESETS.map(({ value, label }) => {
        const range = effortDateBounds(value, now);
        const selected =
          Date.parse(from) === Date.parse(range.from) &&
          Date.parse(to) === Date.parse(range.to);
        return (
          <button
            key={value}
            type="button"
            aria-pressed={selected}
            className={`join-item btn btn-sm ${selected ? "btn-neutral" : "btn-ghost"}`}
            onClick={() => change(effortDateBounds(value))}
          >
            {label}
          </button>
        );
      })}
    </div>
  );
}
