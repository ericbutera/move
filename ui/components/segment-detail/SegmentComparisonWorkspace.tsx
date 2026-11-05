"use client";
import { useMemo, useState } from "react";
import {
  liveRows,
  playbackLimit,
  type Attempt,
  type SegmentPoint,
} from "@/lib/segmentDetail";
import { comparisonPlaybackRate, type PlaybackPace } from "@/lib/playbackPace";
import { usePlaybackClock } from "@/lib/usePlaybackClock";
import SegmentComparisonChart from "./SegmentComparisonChart";
import RaceViewerMap from "./RaceViewerMap";
import ComparisonAthletes from "./ComparisonAthletes";
import PlaybackControls from "./PlaybackControls";
import ComparisonPaceControl from "./ComparisonPaceControl";
import ComparisonSignals from "./ComparisonSignals";
type Props = {
  points: SegmentPoint[];
  efforts: Attempt[];
  remove: (id: string) => void;
};
export default function SegmentComparisonWorkspace({
  points,
  efforts,
  remove,
}: Props) {
  const [pace, setPace] = useState<PlaybackPace>("auto");
  const limit = playbackLimit(efforts);
  const playback = usePlaybackClock(limit, comparisonPlaybackRate(limit, pace));
  const rows = useMemo(
    () => liveRows(efforts, playback.seconds),
    [efforts, playback.seconds],
  );
  return (
    <div className="overflow-hidden border border-base-300 bg-base-200">
      <div className="grid grid-cols-1 gap-0 xl:grid-cols-[minmax(0,1fr)_minmax(24rem,0.78fr)]">
        <div className="min-w-0 border-b border-base-300 xl:order-2 xl:border-b-0 xl:border-l">
          <ComparisonAthletes rows={rows} remove={remove} />
        </div>
        <div className="min-h-96 min-w-0 xl:order-1">
          <RaceViewerMap points={points} efforts={efforts} rows={rows} />
        </div>
      </div>
      <div className="border-t border-base-300">
        <PlaybackControls playback={playback} limit={limit}>
          <ComparisonPaceControl value={pace} change={setPace} />
        </PlaybackControls>
      </div>
      <SegmentComparisonChart points={points} efforts={efforts} rows={rows} />
      <ComparisonSignals efforts={efforts} />
    </div>
  );
}
