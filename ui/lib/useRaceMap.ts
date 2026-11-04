"use client";
import { useRaceMapInstance } from "./useRaceMapInstance";
import { updateRaceMarkers } from "./raceMapMarkers";
import type { Attempt, liveRows } from "./segmentDetail";
import type { RouteGeometry } from "./routeMapGeometry";
export function useRaceMap(route: RouteGeometry, efforts: Attempt[]) {
  const { ref, runtime, error } = useRaceMapInstance(route, efforts);
  function update(rows: ReturnType<typeof liveRows>, follow: boolean) {
    if (!runtime) return;
    updateRaceMarkers(runtime.markers, rows);
    const leader = rows.reduce<(typeof rows)[number] | null>(
      (best, row) =>
        !best || (row.point?.progress ?? 0) > (best.point?.progress ?? 0)
          ? row
          : best,
      null,
    );
    if (follow && leader?.point)
      runtime.map.jumpTo({
        center: [leader.point.longitude, leader.point.latitude],
      });
  }
  return { ref, error, update };
}
