"use client";
import { PLAYBACK_PACES, type PlaybackPace } from "@/lib/playbackPace";
export default function ComparisonPaceControl({
  value,
  change,
}: {
  value: PlaybackPace;
  change: (value: PlaybackPace) => void;
}) {
  return (
    <div className="join shrink-0" aria-label="Comparison playback pace">
      {PLAYBACK_PACES.map((option) => (
        <button
          key={option.key}
          type="button"
          className={
            "join-item btn btn-sm " +
            (value === option.key ? "btn-neutral" : "btn-ghost")
          }
          aria-pressed={value === option.key}
          onClick={() => change(option.key)}
        >
          {option.label}
        </button>
      ))}
    </div>
  );
}
