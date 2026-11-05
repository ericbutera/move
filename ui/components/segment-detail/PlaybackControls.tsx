import type { ReactNode } from "react";
import type { PlaybackClock } from "@/lib/usePlaybackClock";
import { formatDuration } from "@/lib/activityFormatting";
import PlaybackToggle from "./PlaybackToggle";
import PlaybackTimeline from "./PlaybackTimeline";
type Props = { playback: PlaybackClock; limit: number; children: ReactNode };
export default function PlaybackControls({ playback, limit, children }: Props) {
  return (
    <div className="flex flex-wrap items-center gap-3 bg-base-100 px-3 py-3 text-base-content sm:px-4">
      <div className="flex min-w-0 flex-1 items-center gap-3">
        <PlaybackToggle playback={playback} limit={limit} />
        <PlaybackTimeline playback={playback} limit={limit} />
        <span className="shrink-0 rounded-full border border-base-300 px-2.5 py-1 text-xs font-semibold tabular-nums max-[420px]:hidden">
          {formatDuration(playback.seconds)} / {formatDuration(limit)}
        </span>
      </div>
      {children}
    </div>
  );
}
