"use client";
import { MAP_BASEMAPS, type MapBasemap } from "@/lib/mapBasemap";
export default function MapBasemapControls({
  value,
  change,
}: {
  value: MapBasemap;
  change: (value: MapBasemap) => void;
}) {
  return (
    <div className="rounded-box border border-base-300/80 bg-base-100/90 p-1 shadow-sm backdrop-blur">
      <div className="flex flex-wrap gap-1" aria-label="Map style">
        {MAP_BASEMAPS.map((option) => (
          <button
            key={option.key}
            type="button"
            className={
              "btn btn-xs " +
              (value === option.key ? "btn-primary" : "btn-ghost")
            }
            aria-pressed={value === option.key}
            onClick={() => change(option.key)}
          >
            {option.label}
          </button>
        ))}
      </div>
    </div>
  );
}
