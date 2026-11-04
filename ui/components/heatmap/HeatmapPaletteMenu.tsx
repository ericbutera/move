"use client";
import { HEATMAP_PALETTES, type HeatmapPaletteId } from "@/lib/heatmapColors";
import HeatmapColorOption from "./HeatmapColorOption";
export default function HeatmapPaletteMenu({
  value,
  choose,
}: {
  value: HeatmapPaletteId;
  choose: (id: HeatmapPaletteId) => void;
}) {
  return (
    <fieldset
      className="dropdown-content z-20 mt-2 grid w-72 grid-cols-2 rounded-box border border-base-300 bg-base-100 p-3 shadow-xl"
      aria-label="Heatmap line color"
    >
      <legend className="sr-only">Heatmap line color</legend>
      {HEATMAP_PALETTES.map((palette) => (
        <HeatmapColorOption
          key={palette.id}
          id={palette.id}
          selected={value === palette.id}
          choose={choose}
        />
      ))}
    </fieldset>
  );
}
