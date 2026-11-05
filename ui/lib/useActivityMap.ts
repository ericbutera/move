"use client";
import { useRouteOverlays } from "./useRouteOverlays";
import { overlayFeatures, type OverlayState } from "./activityMapOverlays";
import type { RouteGeometry } from "./routeMapGeometry";
import type { RouteMapOverlayLayers } from "./RouteMapNavigationControl";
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
  return useRouteOverlays(route, {
    features: overlayFeatures(controls.layers),
    basemap: controls.basemap,
    visibility: controls.visibility,
    select: controls.toggle,
    hover: controls.hover,
  });
}
