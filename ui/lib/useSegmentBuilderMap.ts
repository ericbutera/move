"use client";
import { useEffect, useMemo, useState } from "react";
import { useRouteOverlays } from "./useRouteOverlays";
import {
  builderSelectionFeatures,
  builderEndpointMarkers,
} from "./segmentBuilderMap";
import type { BuilderPoint } from "./segmentBuilder";
import type { MapBasemap } from "./mapBasemap";
export function useSegmentBuilderMap(
  points: BuilderPoint[],
  selected: BuilderPoint[],
) {
  const [basemap, setBasemap] = useState<MapBasemap>("default");
  const route = useMemo(() => ({ parts: [{ points }] }), [points]);
  const features = useMemo(
    () => builderSelectionFeatures(selected),
    [selected],
  );
  const map = useRouteOverlays(route, {
    basemap,
    features,
    select: () => undefined,
    hover: () => undefined,
  });
  const first = selected[0],
    last = selected.at(-1);
  useEffect(() => {
    if (!map.runtime || !first || !last) return;
    return builderEndpointMarkers(map.runtime, first, last);
  }, [map.runtime, first, last]);
  return { ...map, basemap, setBasemap };
}
