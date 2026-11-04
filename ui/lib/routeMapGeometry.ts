import type { GeoJSONSourceSpecification } from "maplibre-gl";
import type { components } from "./openapi";

export type RouteGeometry = Pick<components["schemas"]["Route"], "parts">;

export function routeMapSource(
  route: RouteGeometry,
): GeoJSONSourceSpecification {
  return {
    type: "geojson",
    data: {
      type: "FeatureCollection",
      features: route.parts
        .filter((part) => part.points.length >= 2)
        .map((part) => ({
          type: "Feature",
          properties: {},
          geometry: {
            type: "LineString",
            coordinates: part.points.map((point) => [
              point.longitude,
              point.latitude,
            ]),
          },
        })),
    },
  };
}

export function routeMapBounds(
  route: RouteGeometry,
): [[number, number], [number, number]] | undefined {
  const points = route.parts.flatMap((part) => part.points);
  if (points.length < 2) return;
  const box = points.reduce(
    (bounds, point) => ({
      west: Math.min(bounds.west, point.longitude),
      east: Math.max(bounds.east, point.longitude),
      south: Math.min(bounds.south, point.latitude),
      north: Math.max(bounds.north, point.latitude),
    }),
    { west: Infinity, east: -Infinity, south: Infinity, north: -Infinity },
  );
  return [
    [box.west, box.south],
    [box.east, box.north],
  ];
}
