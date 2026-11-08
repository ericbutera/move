import type { GeoJSONSource, Map } from "maplibre-gl";
import type { overlayFeatures } from "./activityMapOverlays";
export const ACTIVITY_OVERLAY_SOURCE = "activity-overlays";
export const ACTIVITY_OVERLAY_LINE = "activity-overlay-line";
export function updateActivityOverlays(
  map: Map,
  data: ReturnType<typeof overlayFeatures>,
) {
  const source = map.getSource<GeoJSONSource>(ACTIVITY_OVERLAY_SOURCE);
  if (source) {
    source.setData(data);
    return;
  }
  map.addSource(ACTIVITY_OVERLAY_SOURCE, { type: "geojson", data });
  map.addLayer({
    id: "activity-overlay-casing",
    type: "line",
    source: ACTIVITY_OVERLAY_SOURCE,
    layout: { "line-join": "round", "line-cap": "round" },
    paint: { "line-color": "#fff", "line-width": 9 },
  });
  map.addLayer({
    id: ACTIVITY_OVERLAY_LINE,
    type: "line",
    source: ACTIVITY_OVERLAY_SOURCE,
    layout: { "line-join": "round", "line-cap": "round" },
    paint: {
      "line-color": ["get", "color"],
      "line-width": ["case", ["get", "focused"], 8, 6],
    },
  });
  if (map.getLayer("route-arrows")) map.moveLayer("route-arrows");
}
