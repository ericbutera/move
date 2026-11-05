import { useEffect } from "react";
import { icon } from "@fortawesome/fontawesome-svg-core";
import { faFlagCheckered, faPlay } from "@fortawesome/free-solid-svg-icons";
import { Marker, type Map } from "maplibre-gl";
import type { RouteGeometry } from "./routeMapGeometry";
function endpointElement(start: boolean) {
  const element = document.createElement("div");
  element.className = "pointer-events-none h-4 w-4";
  element.setAttribute("role", "img");
  element.setAttribute("aria-label", start ? "Route start" : "Route finish");
  element.innerHTML = icon(start ? faPlay : faFlagCheckered, {
    styles: {
      display: "block",
      width: "16px",
      height: "16px",
      color: start ? "#16a34a" : "#0f172a",
      stroke: "#ffffff",
      "stroke-width": "24",
      "stroke-linejoin": "round",
      "paint-order": "stroke",
    },
    attributes: { "aria-hidden": "true" },
  }).html.join("");
  return element;
}
export function routeEndpointMarkers(map: Map, route: RouteGeometry) {
  const points = route.parts.flatMap((part) => part.points);
  if (points.length < 2) return;
  const markers = [points[0], points.at(-1)!].map((point, index) =>
    new Marker({ element: endpointElement(index === 0), anchor: "center" })
      .setLngLat([point.longitude, point.latitude])
      .addTo(map),
  );
  return () => markers.forEach((marker) => marker.remove());
}

export function useRouteEndpoints(map: Map | null, route: RouteGeometry) {
  useEffect(() => {
    if (map) return routeEndpointMarkers(map, route);
  }, [map, route]);
}
