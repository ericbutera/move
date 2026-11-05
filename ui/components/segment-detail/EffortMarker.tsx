import type { LiveRow } from "@/lib/segmentDetail";
export default function EffortMarker({ row }: { row: LiveRow }) {
  return (
    <span
      className="inline-flex size-6 shrink-0 items-center justify-center rounded-full text-xs font-semibold text-white"
      style={{ backgroundColor: row.color }}
    >
      {row.markerLabel}
    </span>
  );
}
