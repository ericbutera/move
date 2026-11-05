import type { Map } from "maplibre-gl";
export const ROUTE_COLOR = "#0060df";
const ARROW_SPACING_PX = 84;
export function addRouteDirections(map: Map, source: string) {
  map.addLayer({
    id: "route-arrows",
    type: "symbol",
    source,
    layout: {
      "symbol-placement": "line",
      "symbol-spacing": ARROW_SPACING_PX,
      "text-field": "▶",
      "text-font": ["Noto Sans Regular"],
      "text-size": 11,
      "text-keep-upright": false,
    },
    paint: {
      "text-color": "#ffffff",
      "text-halo-color": ROUTE_COLOR,
      "text-halo-width": 1.1,
      "text-opacity": 0.96,
    },
  });
}
