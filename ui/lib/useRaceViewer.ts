"use client";
import { useMemo, useState } from "react";
import { useSearchParams } from "next/navigation";
import {
  liveRows,
  playbackLimit,
  RACE_PLAYBACK_SPEED_OPTIONS,
  type Attempt,
} from "./segmentDetail";
import { useSegmentPlayback } from "./useSegmentPlayback";
import type { MapBasemap } from "./mapBasemap";
export function useRaceViewer(efforts: Attempt[]) {
  const [basemap, setBasemap] = useState<MapBasemap>("default"),
    [follow, setFollow] = useState(true);
  const speed = Number(useSearchParams().get("pace"));
  const limit = playbackLimit(efforts);
  const playback = useSegmentPlayback(
    limit,
    RACE_PLAYBACK_SPEED_OPTIONS.includes(speed) ? speed : 1,
  );
  const rows = useMemo(
    () => liveRows(efforts, playback.seconds),
    [efforts, playback.seconds],
  );
  return { basemap, setBasemap, follow, setFollow, limit, playback, rows };
}
