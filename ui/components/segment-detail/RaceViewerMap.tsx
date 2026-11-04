"use client";
import { useEffect, useMemo, useState } from "react";
import { liveRows, type Attempt } from "@/lib/segmentDetail";
import RaceMapFollowControl from "./RaceMapFollowControl";
import { useRaceMap } from "@/lib/useRaceMap";
export default function RaceViewerMap({
  efforts,
  seconds,
}: {
  efforts: Attempt[];
  seconds: number;
}) {
  const [follow, setFollow] = useState(false);
  const route = useMemo(
    () => ({ parts: efforts.map((effort) => ({ points: effort.points })) }),
    [efforts],
  );
  const { ref, error, update } = useRaceMap(route, efforts);
  const rows = useMemo(() => liveRows(efforts, seconds), [efforts, seconds]);
  useEffect(() => {
    update(rows, follow);
  }, [rows, follow, update]);
  return (
    <section className="relative overflow-hidden rounded-box border border-base-300">
      <div
        ref={ref}
        className="h-[60vh] min-h-80"
        role="img"
        aria-label="Selected attempts on the race map"
      />
      <RaceMapFollowControl value={follow} change={setFollow} />
      {error && (
        <p role="alert" className="bg-base-100 p-3">
          Map unavailable. Playback and rider progress remain available below.
        </p>
      )}
    </section>
  );
}
