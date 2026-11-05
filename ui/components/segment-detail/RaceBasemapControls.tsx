"use client";
import { MAP_BASEMAPS, type MapBasemap } from "@/lib/mapBasemap";
export default function RaceBasemapControls({
  value,
  change,
}: {
  value: MapBasemap;
  change: (value: MapBasemap) => void;
}) {
  return (
    <div className="rounded-box border border-base-300/80 bg-base-100/90 p-1 shadow-sm backdrop-blur">
      <div className="join shrink-0" aria-label="Map style">
        {MAP_BASEMAPS.map((option) => (
          <button
            key={option.key}
            type="button"
            className={
              "join-item btn btn-sm " +
              (value === option.key
                ? "btn-primary"
                : "bg-base-100 text-base-content")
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
