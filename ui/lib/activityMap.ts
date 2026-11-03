import {
  Map,
  NavigationControl,
  ScaleControl,
  setWorkerUrl,
} from "maplibre-gl";
import type { components } from "./openapi";
import { routeMapBounds, routeMapSource } from "./routeMapGeometry";

// MapLibre's worker is a separate asset; bundlers need an explicit URL.
setWorkerUrl(
  new URL(
    "maplibre-gl/dist/maplibre-gl-worker.mjs",
    import.meta.url,
  ).toString(),
);

type Route = components["schemas"]["Route"];

function addRoute(map: Map, route: Route) {
  map.addSource("activity-route", routeMapSource(route));
  map.addLayer({
    id: "route-casing",
    type: "line",
    source: "activity-route",
    layout: { "line-join": "round", "line-cap": "round" },
    paint: { "line-color": "#ffffff", "line-width": 9 },
  });
  map.addLayer({
    id: "route-line",
    type: "line",
    source: "activity-route",
    layout: { "line-join": "round", "line-cap": "round" },
    paint: { "line-color": "#0060df", "line-width": 6 },
  });
  const bounds = routeMapBounds(route);
  if (bounds) map.fitBounds(bounds, { padding: 40, maxZoom: 16, duration: 0 });
}

export function createActivityMap(
  container: HTMLDivElement,
  route: Route,
  callbacks: { theme: string; onError: () => void; onLoad: () => void },
) {
  const map = new Map({
    container,
    style:
      callbacks.theme === "dark"
        ? "/map-styles/fiord-v1.json"
        : "/map-styles/route-light-v1.json",
    center: [0, 0],
    zoom: 1,
    attributionControl: { compact: true },
  });
  map.addControl(new NavigationControl({ showCompass: false }), "top-right");
  map.addControl(new ScaleControl(), "bottom-left");
  map.on("error", callbacks.onError);
  map.once("load", () => {
    addRoute(map, route);
    callbacks.onLoad();
  });
  return () => map.remove();
}
