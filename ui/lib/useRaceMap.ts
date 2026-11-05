"use client";
import { useCallback, useEffect, useRef } from "react";
import type { Marker } from "maplibre-gl";
import { useRouteMapInstance } from "./useRouteMapInstance";
import { createRaceMarkers, updateRaceMarkers } from "./raceMapMarkers";
import type { Attempt, LiveRow } from "./segmentDetail";
import type { RouteGeometry } from "./routeMapGeometry";
import type { MapBasemap } from "./mapBasemap";
const FOLLOW_LEADER_ZOOM = 19;
export function useRaceMap(
  route: RouteGeometry,
  efforts: Attempt[],
  basemap: MapBasemap,
) {
  const { ref, runtime, error } = useRouteMapInstance(route, basemap);
  const markers = useRef<Marker[]>([]),
    following = useRef<typeof runtime>(null);
  useEffect(() => {
    if (!runtime) return;
    const next = createRaceMarkers(runtime, efforts);
    markers.current = next;
    return () => {
      next.forEach((marker) => marker.remove());
      markers.current = [];
    };
  }, [runtime, efforts]);
  const update = useCallback(
    (rows: LiveRow[], follow: boolean) => {
      if (!runtime) return;
      updateRaceMarkers(markers.current, rows);
      const leader = rows.find((row) => row.isLeader);
      if (follow && leader?.point)
        runtime.jumpTo({
          center: [leader.point.longitude, leader.point.latitude],
          ...(following.current === runtime
            ? {}
            : { zoom: FOLLOW_LEADER_ZOOM }),
        });
      if (follow && leader?.point) following.current = runtime;
    },
    [runtime],
  );
  return { ref, error, update };
}
