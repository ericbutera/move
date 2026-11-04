// Preserve Bike's settled-camera behavior without replaying moves during gestures.
import type { Map } from "maplibre-gl";
import type { components } from "./openapi";
export function savedCamera() {
  const params = new URLSearchParams(window.location.search);
  const values = ["lng", "lat", "zoom"].map((key) =>
    Number(params.get(key) ?? NaN),
  );
  const [lng, lat, zoom] = values;
  if (
    !values.every(Number.isFinite) ||
    Math.abs(lng) > 180 ||
    Math.abs(lat) > 85 ||
    zoom < 0 ||
    zoom > 22
  )
    return null;
  return { center: [lng, lat] as [number, number], zoom };
}
export function initializeHeatmapCamera(
  map: Map,
  metadata: components["schemas"]["HeatmapMetadata"],
) {
  const saved = savedCamera();
  if (saved) map.jumpTo(saved);
  else if (
    metadata.west != null &&
    metadata.south != null &&
    metadata.east != null &&
    metadata.north != null
  )
    map.fitBounds(
      [
        [metadata.west, metadata.south],
        [metadata.east, metadata.north],
      ],
      { padding: 40, maxZoom: 16, duration: 0 },
    );
  function save() {
    const center = map.getCenter(),
      url = new URL(window.location.href);
    url.searchParams.set("lng", center.lng.toFixed(6));
    url.searchParams.set("lat", center.lat.toFixed(6));
    url.searchParams.set("zoom", map.getZoom().toFixed(2));
    window.history.replaceState(window.history.state, "", url);
  }
  function restore() {
    const camera = savedCamera();
    if (camera) map.jumpTo(camera);
  }
  map.on("moveend", save);
  window.addEventListener("popstate", restore);
  return () => {
    map.off("moveend", save);
    window.removeEventListener("popstate", restore);
  };
}
