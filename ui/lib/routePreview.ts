import type { components } from "./openapi";

type Route = components["schemas"]["Route"];
type Coordinate = components["schemas"]["Coordinate"];

function routeBounds(points: Coordinate[]) {
  return points.reduce(
    (box, point) => ({
      west: Math.min(box.west, point.longitude),
      east: Math.max(box.east, point.longitude),
      south: Math.min(box.south, point.latitude),
      north: Math.max(box.north, point.latitude),
    }),
    { west: Infinity, east: -Infinity, south: Infinity, north: -Infinity },
  );
}

export function routePreviewPath(route: Route) {
  const points = route.parts.flatMap((part) => part.points);
  if (points.length < 2) return "";
  const box = routeBounds(points);
  const longitude = Math.max(box.east - box.west, 0.000001);
  const latitude = Math.max(box.north - box.south, 0.000001);
  const scale = Math.min(920 / longitude, 220 / latitude);
  const left = (1000 - longitude * scale) / 2;
  const top = (300 - latitude * scale) / 2;
  return route.parts
    .map((part) =>
      part.points
        .map((point, index) => {
          const x = left + (point.longitude - box.west) * scale;
          const y = 300 - top - (point.latitude - box.south) * scale;
          return `${index === 0 ? "M" : "L"} ${x.toFixed(1)} ${y.toFixed(1)}`;
        })
        .join(" "),
    )
    .join(" ");
}
