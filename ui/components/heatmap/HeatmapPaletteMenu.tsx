"use client";
import { HEATMAP_PALETTES, type HeatmapPaletteId } from "@/lib/heatmapColors";
import HeatmapEmphasis from "./HeatmapEmphasis";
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
      className="dropdown-content z-20 mt-2 w-72 rounded-box border border-base-300 bg-base-100 p-4 shadow-xl"
      aria-label="Heatmap line color"
    >
      <legend className="sr-only">Heatmap line color</legend>
      <p className="mb-3 font-semibold">Color</p>
      <div className="grid grid-cols-2 gap-2">
        {HEATMAP_PALETTES.map((palette) => (
          <HeatmapColorOption
            key={palette.id}
            id={palette.id}
            selected={value === palette.id}
            choose={choose}
          />
        ))}
      </div>
      <HeatmapEmphasis />
    </fieldset>
  );
}
