"use client";
import { useHeatmapEmphasis } from "@/lib/useHeatmapEmphasis";
import { emphasisLabel } from "@/lib/heatmapEmphasis";
export default function HeatmapEmphasis() {
  const { value, setValue } = useHeatmapEmphasis();
  const label = emphasisLabel(value);
  return (
    <div className="mt-4 border-t border-base-300 pt-3">
      <label htmlFor="heatmap-emphasis" className="text-sm font-semibold">
        Route emphasis
      </label>
      <output
        htmlFor="heatmap-emphasis"
        className="mb-3 block text-xs opacity-70"
      >
        {label}
      </output>
      <input
        id="heatmap-emphasis"
        type="range"
        min={-100}
        max={100}
        step={5}
        value={value}
        aria-valuetext={label}
        className="range range-primary range-xs w-full"
        onChange={(event) => setValue(Number(event.target.value))}
      />
      <div
        className="mt-2 flex justify-between text-[10px] opacity-70"
        aria-hidden="true"
      >
        <span>Less ridden</span>
        <span>All equally</span>
        <span>More ridden</span>
      </div>
    </div>
  );
}
