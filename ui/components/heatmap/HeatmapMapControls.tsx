"use client";
export default function HeatmapMapControls({
  fit,
  locate,
}: {
  fit: () => void;
  locate: () => void;
}) {
  return (
    <div className="absolute left-3 top-3 flex gap-2">
      <button className="btn btn-sm" type="button" onClick={fit}>
        Fit rides
      </button>
      <button className="btn btn-sm" type="button" onClick={locate}>
        Use my location
      </button>
    </div>
  );
}
