import type { Map } from "maplibre-gl";
export type MapCamera = { center: [number, number]; zoom: number };
export function captureCamera(map: Map): MapCamera {
  const center = map.getCenter();
  return { center: [center.lng, center.lat], zoom: map.getZoom() };
}
