import { routeMapBounds, type RouteGeometry } from "./routeMapGeometry";

export function routePreviewPath(route: RouteGeometry) {
  const bounds = routeMapBounds(route);
  if (!bounds) return "";
  const [[west, south], [east, north]] = bounds;
  const longitude = Math.max(east - west, 0.000001);
  const latitude = Math.max(north - south, 0.000001);
  const scale = Math.min(920 / longitude, 220 / latitude);
  const left = (1000 - longitude * scale) / 2;
  const top = (300 - latitude * scale) / 2;
  return route.parts
    .map((part) =>
      part.points
        .map((point, index) => {
          const x = left + (point.longitude - west) * scale;
          const y = 300 - top - (point.latitude - south) * scale;
          return `${index === 0 ? "M" : "L"} ${x.toFixed(1)} ${y.toFixed(1)}`;
        })
        .join(" "),
    )
    .join(" ");
}
