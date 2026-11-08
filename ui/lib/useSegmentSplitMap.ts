"use client";
import { useMemo, useState } from "react";
import { useRouteOverlays } from "./useRouteOverlays";
import { splitFeatures, type SplitControls } from "./segmentSplits";
import type { SegmentPoint } from "./segmentDetail";
import type { MapBasemap } from "./mapBasemap";
import { splitMarkerFeatures, SPLIT_MARKERS } from "./segmentSplitMapLayers";
import { useSplitMapLayers } from "./useSplitMapLayers";
import { ACTIVITY_OVERLAY_LINE } from "./activityMapLayers";
const INTERACTIVE_LAYERS = [ACTIVITY_OVERLAY_LINE, SPLIT_MARKERS];
export function useSegmentSplitMap(
  points: SegmentPoint[],
  count: number,
  controls: SplitControls,
) {
  const [basemap, setBasemap] = useState<MapBasemap>("default");
  const route = useMemo(() => ({ parts: [{ points }] }), [points]);
  const features = useMemo(
    () => splitFeatures(points, count, controls.active),
    [points, count, controls.active],
  );
  const { ref, error, retry, runtime } = useRouteOverlays(route, {
    interactiveLayers: INTERACTIVE_LAYERS,
    basemap,
    features,
    select: (_kind, id) => controls.select(Number(id)),
    hover: (id) => controls.hover(id === null ? null : Number(id)),
  });
  const markers = useMemo(
    () => splitMarkerFeatures(points, count, controls.active),
    [points, count, controls.active],
  );
  useSplitMapLayers(runtime, markers);
  return { ref, error, retry, basemap, setBasemap };
}
