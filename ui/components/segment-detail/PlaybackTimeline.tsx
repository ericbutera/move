"use client";
import type { PlaybackClock } from "@/lib/usePlaybackClock";
export default function PlaybackTimeline({
  playback,
  limit,
}: {
  playback: PlaybackClock;
  limit: number;
}) {
  return (
    <input
      type="range"
      min={0}
      max={Math.max(limit, 1)}
      step={0.1}
      value={playback.seconds}
      className="range range-primary w-full sm:order-2 sm:min-w-0 sm:flex-1"
      disabled={limit <= 0}
      aria-label="Playback timeline"
      onChange={(event) => playback.seek(Number(event.target.value))}
    />
  );
}
