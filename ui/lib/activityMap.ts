import {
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

// MapLibre's worker is a separate asset; bundlers need an explicit URL.
setWorkerUrl(
  new URL(
    "maplibre-gl/dist/maplibre-gl-worker.mjs",
    import.meta.url,
  ).toString(),
);

type Route = RouteGeometry;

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
}

export function createRouteMap(
  container: HTMLDivElement,
  route: Route,
  callbacks: {
    theme: string;
    style?: string | StyleSpecification;
    onError: () => void;
    onLoad: () => void;
    overlay?: Route;
  },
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
    attributionControl: { compact: true },
  });
  map.addControl(new NavigationControl({ showCompass: false }), "top-right");
  map.addControl(new ScaleControl(), "bottom-left");
  map.on("error", callbacks.onError);
  let fitted = false;
  map.on("style.load", () => {
    addRoute(map, route);
    if (callbacks.overlay) addEffortOverlay(map, callbacks.overlay);
    const bounds = routeMapBounds(route);
    if (!fitted && bounds)
      map.fitBounds(bounds, { padding: 40, maxZoom: 16, duration: 0 });
    fitted = true;
    callbacks.onLoad();
  });
  return map;
}

export function createActivityMap(
  container: HTMLDivElement,
  route: Route,
  callbacks: {
    theme: string;
    style?: string | StyleSpecification;
    onError: () => void;
    onLoad: () => void;
    overlay?: Route;
  },
) {
  const map = createRouteMap(container, route, callbacks);
  return () => map.remove();
}

function addEffortOverlay(map: Map, route: Route) {
  map.addSource("selected-effort", routeMapSource(route));
  map.addLayer({
    id: "selected-effort-line",
    type: "line",
    source: "selected-effort",
    layout: { "line-cap": "round", "line-join": "round" },
    paint: { "line-color": "#ea580c", "line-width": 8 },
  });
}
