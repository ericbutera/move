import {
  AttributionControl,
  Map,
  NavigationControl,
  ScaleControl,
  setWorkerUrl,
  type StyleSpecification,
} from "maplibre-gl";
import {
  routeMapBounds,
  routeMapSource,
  type RouteGeometry,
} from "./routeMapGeometry";

import { addRouteDirections, ROUTE_COLOR } from "./routeMapDirections";

// MapLibre's worker is a separate asset; bundlers need an explicit URL.
setWorkerUrl(
  new URL(
    "maplibre-gl/dist/maplibre-gl-worker.mjs",
    import.meta.url,
  ).toString(),
);

type Route = RouteGeometry;

type RouteMapOptions = {
  theme: string;
  style?: string | StyleSpecification;
  navigation?: NavigationControl;
  navigationPosition?: "top-right" | "bottom-right";
  onError: () => void;
  onLoad: () => void;
};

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
    paint: { "line-color": ROUTE_COLOR, "line-width": 6 },
  });
  addRouteDirections(map, "activity-route");
}

export function createRouteMap(
  container: HTMLDivElement,
  route: Route,
  callbacks: RouteMapOptions,
) {
  const map = new Map({
    container,
    style:
      callbacks.style ??
      (callbacks.theme === "dark"
        ? "/map-styles/fiord-v1.json"
        : "/map-styles/route-light-v1.json"),
    center: [0, 0],
    zoom: 1,
    attributionControl: false,
  });
  map.addControl(new AttributionControl({ compact: false }), "bottom-left");
  map.addControl(
    callbacks.navigation ?? new NavigationControl({ showCompass: false }),
    callbacks.navigationPosition ?? "top-right",
  );
  map.addControl(new ScaleControl(), "bottom-left");
  map.on("error", callbacks.onError);
  let fitted = false;
  map.on("style.load", () => {
    addRoute(map, route);
    const bounds = routeMapBounds(route);
    if (!fitted && bounds)
      map.fitBounds(bounds, { padding: 40, maxZoom: 16, duration: 0 });
    fitted = true;
    callbacks.onLoad();
  });
  return map;
}
