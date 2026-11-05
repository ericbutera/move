"use client";
import {
  useEffect,
  useEffectEvent,
  useRef,
  useState,
  type RefObject,
} from "react";
import { useTheme } from "next-themes";
import type { Map } from "maplibre-gl";
import { useMapNavigation } from "./useMapNavigation";
import type { RouteMapOverlayLayers } from "./RouteMapNavigationControl";
import { roadShieldStyle } from "./roadShieldStyle";
import { useRouteEndpoints } from "./routeMapEndpoints";
import { createRouteMap } from "./activityMap";
import { basemapStyle, type MapBasemap } from "./mapBasemap";
import type { RouteGeometry } from "./routeMapGeometry";
export function useRouteMapInstance(
  route: RouteGeometry,
  basemap: MapBasemap,
  layers?: RouteMapOverlayLayers,
) {
  const navigation = useMapNavigation(layers);
  const ref = useRef<HTMLDivElement>(null);
  const { resolvedTheme = "light" } = useTheme();
  const [error, setError] = useState(false),
    [attempt, setAttempt] = useState(0),
    [runtime, setRuntime] = useState<Map | null>(null);
  const style = basemapStyle(basemap, resolvedTheme);
  const initialStyle = useEffectEvent(() => style);
  const loaded = useEffectEvent((map: Map) => {
    setRuntime(map);
    setError(false);
  });
  const appliedStyleRef = useRef(style);
  useEffect(() => {
    if (!ref.current) return;
    try {
      const next = initialStyle();
      appliedStyleRef.current = next;
      const instance = createRouteMap(ref.current, route, {
        theme: "light",
        navigation,
        style: next,
        onError: () => setError(true),
        onLoad: () => loaded(instance),
      });
      return () => instance.remove();
    } catch {
      queueMicrotask(() => setError(true));
    }
  }, [route, attempt, navigation]);
  useBasemapStyle(runtime, style, appliedStyleRef);
  useRouteEndpoints(runtime, route);
  return { ref, runtime, error, retry: () => setAttempt((value) => value + 1) };
}

function useBasemapStyle(
  runtime: Map | null,
  style: ReturnType<typeof basemapStyle>,
  appliedStyleRef: RefObject<ReturnType<typeof basemapStyle>>,
) {
  useEffect(() => {
    if (!runtime || appliedStyleRef.current === style) return;
    appliedStyleRef.current = style;
    runtime.setStyle(style, {
      transformStyle: (_previous, next) => roadShieldStyle(next),
    });
  }, [runtime, style, appliedStyleRef]);
}
