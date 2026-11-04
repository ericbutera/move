"use client";
import { liveRows, type Attempt } from "@/lib/segmentDetail";
import { useSegmentPlayback } from "@/lib/useSegmentPlayback";
import RaceViewerMap from "./RaceViewerMap";
import RacePlaybackControls from "./RacePlaybackControls";
import RaceRiderCard from "./RaceRiderCard";
export default function RacePlaybackWorkspace({
  efforts,
}: {
  efforts: Attempt[];
}) {
  const limit = Math.max(
    0,
    ...efforts.map((effort) => effort.duration_seconds ?? 0),
  );
  const playback = useSegmentPlayback(limit);
  const rows = liveRows(efforts, playback.seconds);
  if (efforts.some((effort) => effort.points.length < 2))
    return (
      <p role="status">
        These attempts do not yet have timed comparison data. Rebuild their
        activity analysis.
      </p>
    );
  return (
    <div className="space-y-4">
      <RaceViewerMap efforts={efforts} seconds={playback.seconds} />
      <RacePlaybackControls playback={playback} limit={limit} />
      <ul className="grid gap-3 md:grid-cols-2">
        {rows.map((row, index) => (
          <RaceRiderCard key={row.effort.id} row={row} index={index} />
        ))}
      </ul>
    </div>
  );
}
