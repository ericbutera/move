"use client";
import { useRef } from "react";
import {
  heatmapPalette,
  heatmapPaletteSwatch,
  type HeatmapPaletteId,
} from "@/lib/heatmapColors";
import HeatmapPaletteMenu from "./HeatmapPaletteMenu";
export default function HeatmapColorPicker({
  value,
  onChange,
}: {
  value: HeatmapPaletteId;
  onChange: (value: HeatmapPaletteId) => void;
}) {
  const details = useRef<HTMLDetailsElement>(null),
    selected = heatmapPalette(value);
  function choose(id: HeatmapPaletteId) {
    onChange(id);
    details.current?.removeAttribute("open");
  }
  return (
    <details
      ref={details}
      name="heatmap-menu"
      className="dropdown dropdown-end"
    >
      <summary
        className="btn btn-sm btn-ghost"
        aria-label={`Heatmap color: ${selected.label}`}
      >
        <span
          className="size-3 rounded-full"
          aria-hidden="true"
          style={{ background: heatmapPaletteSwatch(selected) }}
        />
        Color
      </summary>
      <HeatmapPaletteMenu value={value} choose={choose} />
    </details>
  );
}
