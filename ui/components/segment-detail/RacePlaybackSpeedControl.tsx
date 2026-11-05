"use client";
import { useRef } from "react";
import { RACE_PLAYBACK_SPEED_OPTIONS } from "@/lib/segmentDetail";
import RaceSpeedOptions from "./RaceSpeedOptions";
export default function RacePlaybackSpeedControl({
  value,
  onChange,
}: {
  value: number;
  onChange: (value: number) => void;
}) {
  const details = useRef<HTMLDetailsElement>(null);
  function choose(speed: number) {
    onChange(speed);
    details.current?.removeAttribute("open");
  }
  const index = Math.max(0, RACE_PLAYBACK_SPEED_OPTIONS.indexOf(value));
  return (
    <details ref={details} className="dropdown dropdown-top sm:dropdown-end">
      <summary className="btn btn-sm">{value}× speed</summary>
      <div className="dropdown-content z-20 w-64 rounded-box border border-base-300 bg-base-100 p-4 shadow-xl">
        <label>
          Playback speed
          <input
            aria-label="Race playback speed"
            className="range range-primary range-xs mt-4"
            type="range"
            min={0}
            max={RACE_PLAYBACK_SPEED_OPTIONS.length - 1}
            step={1}
            value={index}
            onChange={(e) =>
              onChange(RACE_PLAYBACK_SPEED_OPTIONS[Number(e.target.value)])
            }
          />
        </label>
        <RaceSpeedOptions value={value} onChange={choose} />
      </div>
    </details>
  );
}
