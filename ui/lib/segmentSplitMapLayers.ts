import type { GeoJSONSource, Map } from "maplibre-gl";
import type { SegmentPoint } from "./segmentDetail";
import { profilePointAt } from "./segmentProfile";
import { overlayColor } from "./activityMapOverlays";
export const SPLIT_MARKERS = "segment-split-markers";
export function splitMarkerFeatures(
  points: SegmentPoint[],
  count: number,
  active: number,
) {
  const length = points.at(-1)?.distance_meters ?? 0;
  return {
    type: "FeatureCollection" as const,
    features:
      length > 0
        ? Array.from({ length: count }, (_, index) => {
            const point = profilePointAt(
              points,
              ((index + 0.5) * length) / count,
            )!;
            return {
              type: "Feature" as const,
              properties: {
                id: String(index + 1),
                kind: "segments",
                label: "S" + (index + 1),
                color: index + 1 === active ? "#f97316" : overlayColor(index),
              },
              geometry: {
                type: "Point" as const,
                coordinates: [point.longitude, point.latitude],
              },
            };
          })
        : [],
  };
}
export function updateSplitMarkers(
  map: Map,
  data: ReturnType<typeof splitMarkerFeatures>,
) {
  const source = map.getSource<GeoJSONSource>(SPLIT_MARKERS);
  if (source) {
    source.setData(data);
    return;
  }
  map.addSource(SPLIT_MARKERS, { type: "geojson", data });
  addSplitMarkerLayers(map);
}
function addSplitMarkerLayers(map: Map) {
  map.addLayer({
    id: SPLIT_MARKERS,
    type: "circle",
    source: SPLIT_MARKERS,
    paint: {
      "circle-radius": 14,
      "circle-color": ["get", "color"],
      "circle-stroke-width": 2,
      "circle-stroke-color": "#ffffff",
    },
  });
  map.addLayer({
    id: "segment-split-labels",
    type: "symbol",
    source: SPLIT_MARKERS,
    layout: {
      "text-field": ["get", "label"],
      "text-font": ["Noto Sans Regular"],
      "text-size": 11,
      "text-allow-overlap": true,
      "text-ignore-placement": true,
    },
    paint: { "text-color": "#ffffff" },
  });
}
