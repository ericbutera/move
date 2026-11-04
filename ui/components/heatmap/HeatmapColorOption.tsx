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
        className="radio radio-sm"
        checked={selected}
        onChange={() => choose(id)}
      />
      <span
        className="size-6 rounded-full"
        aria-hidden="true"
        style={{ background: color }}
      />
      <span>{palette.label}</span>
    </label>
  );
}
