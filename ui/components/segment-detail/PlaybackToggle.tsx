"use client";
import { faPause, faPlay } from "@fortawesome/free-solid-svg-icons";
import { FontAwesomeIcon } from "@fortawesome/react-fontawesome";
import type { PlaybackClock } from "@/lib/usePlaybackClock";
export default function PlaybackToggle({
  playback,
  limit,
}: {
  playback: PlaybackClock;
  limit: number;
}) {
  let label = "Play playback";
  if (playback.seconds >= limit) label = "Replay playback";
  if (playback.playing) label = "Pause playback";
  return (
    <button
      type="button"
      className="btn btn-sm btn-circle shrink-0 border-0 bg-orange-500 text-white hover:bg-orange-600"
      disabled={limit <= 0}
      aria-label={label}
      onClick={playback.toggle}
    >
      <FontAwesomeIcon
        icon={playback.playing ? faPause : faPlay}
        className="h-4 w-4"
      />
    </button>
  );
}
