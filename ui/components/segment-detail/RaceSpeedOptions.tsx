"use client";
import { RACE_PLAYBACK_SPEED_OPTIONS } from "@/lib/segmentDetail";
export default function RaceSpeedOptions({
  value,
  onChange,
}: {
  value: number;
  onChange: (value: number) => void;
}) {
  return (
    <div className="mt-3 grid grid-cols-5 gap-1">
      {RACE_PLAYBACK_SPEED_OPTIONS.map((speed) => (
        <button
          key={speed}
          type="button"
          className={`btn btn-xs ${speed === value ? "btn-primary" : "btn-ghost"}`}
          onClick={() => onChange(speed)}
        >
          {speed}×
        </button>
      ))}
    </div>
  );
}
