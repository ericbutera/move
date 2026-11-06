"use client";
import {
  heatmapPalette,
  heatmapPaletteColor,
  type HeatmapPaletteId,
} from "@/lib/heatmapColors";
export default function HeatmapColorOption({
  id,
  selected,
  choose,
}: {
  id: HeatmapPaletteId;
  selected: boolean;
  choose: (id: HeatmapPaletteId) => void;
}) {
  const palette = heatmapPalette(id),
    color = heatmapPaletteColor(palette);
  return (
    <label className="flex cursor-pointer items-center gap-2 rounded-lg p-2 hover:bg-base-200">
      <input
        type="radio"
        name="heatmap-color"
        value={id}
        className="peer sr-only"
        checked={selected}
        onChange={() => choose(id)}
      />
      <span
        className="size-7 shrink-0 rounded-full border-2 border-base-100 ring-1 ring-base-300 peer-checked:ring-2 peer-checked:ring-primary peer-focus-visible:outline-2 peer-focus-visible:outline-offset-4 peer-focus-visible:outline-primary"
        aria-hidden="true"
        style={{
          background: `linear-gradient(90deg, ${color}, color-mix(in srgb, ${color} 30%, transparent))`,
        }}
      />
      <span className="text-sm peer-checked:font-semibold">
        {palette.label}
      </span>
    </label>
  );
}
