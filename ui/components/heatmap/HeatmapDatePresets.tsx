"use client";
import {
  heatmapDatePreset,
  type HeatmapDatePreset,
} from "@/lib/heatmapDatePreset";
const PRESETS: { value: HeatmapDatePreset; label: string }[] = [
  { value: "all", label: "All time" },
  { value: "year", label: "This year" },
  { value: "month", label: "Last 30 days" },
];
export default function HeatmapDatePresets({
  change,
}: {
  change: (range: { from: string; to: string }) => void;
}) {
  return (
    <div
      className="mt-3 flex flex-wrap gap-1"
      aria-label="Heatmap date presets"
    >
      {PRESETS.map((preset) => (
        <button
          key={preset.value}
          className="btn btn-sm btn-ghost"
          type="button"
          onClick={() => change(heatmapDatePreset(preset.value))}
        >
          {preset.label}
        </button>
      ))}
    </div>
  );
}
