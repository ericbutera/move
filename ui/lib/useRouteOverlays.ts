"use client";
import { useEffect, useEffectEvent } from "react";
import type { MapLayerMouseEvent } from "maplibre-gl";
import type { RouteMapOverlayLayers } from "./RouteMapNavigationControl";
import { useRouteMapInstance } from "./useRouteMapInstance";
import {
  updateActivityOverlays,
  ACTIVITY_OVERLAY_LINE,
} from "./activityMapLayers";
import { type overlayFeatures } from "./activityMapOverlays";
import type { RouteGeometry } from "./routeMapGeometry";
import type { MapBasemap } from "./mapBasemap";
import type { OverlayKind } from "./activityMapSelection";
const DEFAULT_INTERACTIVE_LAYERS = [ACTIVITY_OVERLAY_LINE];
export type RouteOverlayControls = {
  interactiveLayers?: string[];
  features: ReturnType<typeof overlayFeatures>;
  basemap: MapBasemap;
  visibility?: RouteMapOverlayLayers;
  select: (kind: OverlayKind, id: string) => void;
  hover: (id: string | null) => void;
};
export function useRouteOverlays(
  route: RouteGeometry,
  controls: RouteOverlayControls,
) {
  const map = useRouteMapInstance(route, controls.basemap, controls.visibility);
  const layers = controls.interactiveLayers ?? DEFAULT_INTERACTIVE_LAYERS;
  const refresh = useEffectEvent(() => {
    if (map.runtime) updateActivityOverlays(map.runtime, controls.features);
  });
  useEffect(() => {
    if (map.runtime?.getLayer("route-line")) refresh();
  }, [map.runtime, controls.features]);
  useEffect(() => {
    const runtime = map.runtime;
    if (!runtime) return;
    const loaded = () => refresh();
    runtime.on("style.load", loaded);
    return () => {
      runtime.off("style.load", loaded);
    };
  }, [map.runtime]);
  useOverlaySelection(map.runtime, layers, controls);
  return map;
}
function useOverlaySelection(
  runtime: ReturnType<typeof useRouteMapInstance>["runtime"],
  layers: string[],
  controls: RouteOverlayControls,
) {
  const click = useEffectEvent((event: MapLayerMouseEvent) => {
    const properties = event.features?.[0]?.properties;
    if (properties)
      controls.select(properties.kind as OverlayKind, properties.id as string);
  });
  const hover = useEffectEvent((id: string | null) => controls.hover(id));
  useEffect(() => {
    if (!runtime) return;
    const clicked = (event: MapLayerMouseEvent) => click(event),
      hovered = (event: MapLayerMouseEvent) =>
        hover((event.features?.[0]?.properties?.id as string) ?? null),
      left = () => hover(null);
    for (const layer of layers) {
      runtime.on("click", layer, clicked);
      runtime.on("mousemove", layer, hovered);
      runtime.on("mouseleave", layer, left);
    }
    return () => {
      for (const layer of layers) {
        runtime.off("click", layer, clicked);
        runtime.off("mousemove", layer, hovered);
        runtime.off("mouseleave", layer, left);
      }
    };
  }, [runtime, layers]);
}
