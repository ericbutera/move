"use client";
import { useEffect, useEffectEvent } from "react";
import type { Map } from "maplibre-gl";
import {
  updateSplitMarkers,
  type splitMarkerFeatures,
} from "./segmentSplitMapLayers";
export function useSplitMapLayers(
  map: Map | null,
  markers: ReturnType<typeof splitMarkerFeatures>,
) {
  const refresh = useEffectEvent(() => {
    if (map?.getLayer("route-line")) updateSplitMarkers(map, markers);
  });
  useEffect(() => {
    refresh();
  }, [map, markers]);
  useEffect(() => {
    if (!map) return;
    const loaded = () => refresh();
    map.on("style.load", loaded);
    return () => {
      map.off("style.load", loaded);
    };
  }, [map]);
}
