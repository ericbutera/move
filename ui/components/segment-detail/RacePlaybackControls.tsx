"use client";
import { formatDuration } from "@/lib/activityFormatting";
import type { useSegmentPlayback } from "@/lib/useSegmentPlayback";
import RacePlaybackSpeedControl from "./RacePlaybackSpeedControl";
export default function RacePlaybackControls({
  playback,
  limit,
}: {
  playback: ReturnType<typeof useSegmentPlayback>;
  limit: number;
}) {
  return (
    <div className="flex flex-wrap items-center gap-3 rounded-box border border-base-300 bg-base-100 p-4">
      <button
        type="button"
        className="btn btn-primary btn-sm"
        onClick={playback.toggle}
      >
        {playback.playing ? "Pause" : "Play"}
      </button>
      <label className="min-w-40 flex-1">
        <span className="sr-only">Race timeline</span>
        <input
          aria-label="Race timeline"
          type="range"
          className="range range-sm"
          min={0}
          max={limit}
          step={0.1}
          value={playback.seconds}
          onChange={(e) => playback.seek(Number(e.target.value))}
        />
      </label>
      <span className="text-sm tabular-nums">
        {formatDuration(playback.seconds)} / {formatDuration(limit)}
      </span>
      <RacePlaybackSpeedControl
        value={playback.speed}
        onChange={playback.setSpeed}
      />
    </div>
  );
}
