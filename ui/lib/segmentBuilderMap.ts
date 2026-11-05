import { Marker, type Map } from "maplibre-gl";
import type { BuilderPoint } from "./segmentBuilder";
export function builderSelectionFeatures(selected: BuilderPoint[]) {
  return {
    type: "FeatureCollection" as const,
    features: [
      {
        type: "Feature" as const,
        properties: {
          id: "selection",
          kind: "segments" as const,
          focused: true,
          color: "#f97316",
        },
        geometry: {
          type: "LineString" as const,
          coordinates: selected.map((point) => [
            point.longitude,
            point.latitude,
          ]),
        },
      },
    ],
  };
}
export function builderEndpointMarkers(
  map: Map,
  first: BuilderPoint,
  last: BuilderPoint,
) {
  const start = new Marker({ color: "#16a34a" })
    .setLngLat([first.longitude, first.latitude])
    .addTo(map);
  const end = new Marker({ color: "#dc2626" })
    .setLngLat([last.longitude, last.latitude])
    .addTo(map);
  start.getElement().setAttribute("aria-label", "Selected start point");
  end.getElement().setAttribute("aria-label", "Selected end point");
  return () => {
    start.remove();
    end.remove();
  };
}
