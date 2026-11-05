import type { useSegmentPlayback } from "@/lib/useSegmentPlayback";
import PlaybackControls from "./PlaybackControls";
import RacePlaybackSpeedControl from "./RacePlaybackSpeedControl";
export default function RacePlaybackControls({
  playback,
  limit,
}: {
  playback: ReturnType<typeof useSegmentPlayback>;
  limit: number;
}) {
  return (
    <div className="overflow-visible rounded-box border border-base-300 bg-base-100 shadow-2xl">
      <PlaybackControls playback={playback} limit={limit}>
        <RacePlaybackSpeedControl
          value={playback.speed}
          onChange={playback.setSpeed}
        />
      </PlaybackControls>
    </div>
  );
}
