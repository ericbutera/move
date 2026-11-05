"use client";
import { useEffect, useEffectEvent } from "react";
import type { MapLayerMouseEvent } from "maplibre-gl";
import type { RouteMapOverlayLayers } from "./RouteMapNavigationControl";
import { useRouteMapInstance } from "./useRouteMapInstance";
import {
  updateActivityOverlays,
  ACTIVITY_OVERLAY_LINE,
} from "./activityMapLayers";
import { overlayFeatures, type OverlayState } from "./activityMapOverlays";
import type { RouteGeometry } from "./routeMapGeometry";
import type { MapBasemap } from "./mapBasemap";
import type { OverlayKind } from "./activityMapSelection";
export type ActivityMapControls = {
  layers: OverlayState[];
  basemap: MapBasemap;
  visibility: RouteMapOverlayLayers;
  toggle: (kind: OverlayKind, id: string) => void;
  hover: (id: string | null) => void;
};
export function useActivityMap(
  route: RouteGeometry,
  controls: ActivityMapControls,
) {
  const map = useRouteMapInstance(route, controls.basemap, controls.visibility);
  const refresh = useEffectEvent(() => {
    if (map.runtime)
      updateActivityOverlays(map.runtime, overlayFeatures(controls.layers));
  });
  const click = useEffectEvent((event: MapLayerMouseEvent) => {
    const properties = event.features?.[0]?.properties;
    if (properties)
      controls.toggle(properties.kind as OverlayKind, properties.id as string);
  });
  const hover = useEffectEvent((id: string | null) => controls.hover(id));
  useEffect(() => {
    if (map.runtime?.getLayer("route-line")) refresh();
  }, [map.runtime, controls.layers]);
  useEffect(() => {
    const runtime = map.runtime;
    if (!runtime) return;
    const loaded = () => refresh(),
      clicked = (event: MapLayerMouseEvent) => click(event),
      hovered = (event: MapLayerMouseEvent) =>
        hover((event.features?.[0]?.properties?.id as string) ?? null),
      left = () => hover(null);
    runtime.on("style.load", loaded);
    runtime.on("click", ACTIVITY_OVERLAY_LINE, clicked);
    runtime.on("mousemove", ACTIVITY_OVERLAY_LINE, hovered);
    runtime.on("mouseleave", ACTIVITY_OVERLAY_LINE, left);
    return () => {
      runtime.off("style.load", loaded);
      runtime.off("click", ACTIVITY_OVERLAY_LINE, clicked);
      runtime.off("mousemove", ACTIVITY_OVERLAY_LINE, hovered);
      runtime.off("mouseleave", ACTIVITY_OVERLAY_LINE, left);
    };
  }, [map.runtime]);
  return map;
}
