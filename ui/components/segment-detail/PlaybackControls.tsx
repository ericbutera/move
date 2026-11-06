import type { ReactNode } from "react";
import type { PlaybackClock } from "@/lib/usePlaybackClock";
import { formatDuration } from "@/lib/activityFormatting";
import PlaybackToggle from "./PlaybackToggle";
import PlaybackTimeline from "./PlaybackTimeline";
type Props = { playback: PlaybackClock; limit: number; children: ReactNode };
export default function PlaybackControls({ playback, limit, children }: Props) {
  return (
    <div className="flex flex-col gap-3 bg-base-100 px-3 py-3 text-base-content sm:flex-row sm:items-center sm:px-4">
      <div className="flex items-center gap-3 sm:contents">
        <PlaybackToggle playback={playback} limit={limit} />
        <span className="ml-auto shrink-0 rounded-full border border-base-300 bg-base-200 px-2.5 py-1 text-xs font-semibold text-base-content/80 tabular-nums sm:order-3 sm:ml-0">
          {formatDuration(playback.seconds)} / {formatDuration(limit)}
        </span>
        {children}
      </div>
      <PlaybackTimeline playback={playback} limit={limit} />
    </div>
  );
}
