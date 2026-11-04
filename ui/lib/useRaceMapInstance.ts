"use client";
import { useEffect, useEffectEvent, useRef, useState } from "react";
import { useTheme } from "next-themes";
import type { Map, Marker } from "maplibre-gl";
import { createRouteMap } from "./activityMap";
import { createRaceMarkers } from "./raceMapMarkers";
import { captureCamera, type MapCamera } from "./mapCamera";
import type { Attempt } from "./segmentDetail";
import type { components } from "./openapi";
type RaceMap = { map: Map; markers: Marker[] };
export function useRaceMapInstance(
  route: components["schemas"]["Route"],
  efforts: Attempt[],
) {
  const ref = useRef<HTMLDivElement>(null),
    camera = useRef<MapCamera | null>(null);
  const { resolvedTheme = "light" } = useTheme();
  const [error, setError] = useState(false),
    [runtime, setRuntime] = useState<RaceMap | null>(null);
  const loaded = useEffectEvent((map: Map) => {
    if (camera.current) map.jumpTo(camera.current);
    setRuntime({ map, markers: createRaceMarkers(map, efforts) });
    setError(false);
  });
  useEffect(() => {
    if (!ref.current) return;
    try {
      const instance = createRouteMap(ref.current, route, {
        theme: resolvedTheme,
        onError: () => setError(true),
        onLoad: () => loaded(instance),
      });
      return () => {
        camera.current = captureCamera(instance);
        instance.remove();
      };
    } catch {
      queueMicrotask(() => setError(true));
    }
  }, [route, resolvedTheme]);
  return { ref, runtime, error };
}
