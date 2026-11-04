import type { Map } from "maplibre-gl";
import type { components } from "./openapi";
export function fitHeatmap(
  map: Map,
  metadata: components["schemas"]["HeatmapMetadata"],
) {
  if (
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
}
export function locateOnMap(map: Map, onError: () => void) {
  if (!navigator.geolocation) {
    onError();
    return;
  }
  navigator.geolocation.getCurrentPosition(
    (position) =>
      map.jumpTo({
        center: [position.coords.longitude, position.coords.latitude],
        zoom: 13,
      }),
    onError,
  );
}
