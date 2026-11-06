// Preserve Bike's settled-camera behavior without replaying moves during gestures.
import type { Map } from "maplibre-gl";
import type { components } from "./openapi";
import { fitHeatmap } from "./heatmapMapActions";
import { localRidingCenter } from "./heatmapOverviewData";
import type { HeatmapView } from "./heatmapView";
const LOCAL_RIDING_ZOOM = 13;
export function positionHeatmap(
  map: Map,
  metadata: components["schemas"]["HeatmapMetadata"],
) {
  const center = localRidingCenter(metadata.locations ?? []);
  if (center) map.jumpTo({ center, zoom: LOCAL_RIDING_ZOOM });
  else fitHeatmap(map, metadata);
}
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
  view: Pick<HeatmapView, "locateInitially">,
) {
  const saved = savedCamera();
  if (saved) map.jumpTo(saved);
  else {
    positionHeatmap(map, metadata);
    view.locateInitially();
  }
  function save() {
    const center = map.getCenter(),
      url = new URL(window.location.href);
    url.searchParams.set("lng", center.lng.toFixed(6));
    url.searchParams.set("lat", center.lat.toFixed(6));
    url.searchParams.set("zoom", map.getZoom().toFixed(2));
    if (url.href !== window.location.href)
      window.history.replaceState(window.history.state, "", url);
  }
  function restore() {
    const camera = savedCamera();
    if (camera) map.jumpTo(camera);
  }
  if (metadata.count > 0) save();
  map.on("moveend", save);
  window.addEventListener("popstate", restore);
  return () => {
    map.off("moveend", save);
    window.removeEventListener("popstate", restore);
  };
}
