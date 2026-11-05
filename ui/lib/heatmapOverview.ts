import type { GeoJSONSource, Map, MapLayerMouseEvent } from "maplibre-gl";
import type { HeatmapView } from "./heatmapView";
import { overviewPoints, type HeatmapLocations } from "./heatmapOverviewData";
import {
  OVERVIEW_SOURCE,
  OVERVIEW_CLUSTERS,
  OVERVIEW_SINGLES,
  OVERVIEW_FOCUS_ZOOM,
  overviewLayers,
} from "./heatmapOverviewLayers";
const MAX_FOCUS_ZOOM = 18;
export function setHeatmapOverview(map: Map, locations: HeatmapLocations) {
  const data = overviewPoints(locations);
  const source = map.getSource<GeoJSONSource>(OVERVIEW_SOURCE);
  if (source) {
    source.setData(data);
    return;
  }
  map.addSource(OVERVIEW_SOURCE, {
    type: "geojson",
    data,
    cluster: true,
    clusterRadius: 64,
    clusterMaxZoom: 6,
  });
  for (const layer of overviewLayers) map.addLayer(layer);
}
export function attachHeatmapOverview(map: Map, view: HeatmapView) {
  const layers = [OVERVIEW_CLUSTERS, OVERVIEW_SINGLES];
  const enter = () => {
    map.getCanvas().style.cursor = "pointer";
  };
  const leave = () => {
    map.getCanvas().style.cursor = "";
  };
  const click = (event: MapLayerMouseEvent) => focusOverview(map, view, event);
  for (const layer of layers) {
    map.on("mouseenter", layer, enter);
    map.on("mouseleave", layer, leave);
    map.on("click", layer, click);
  }
  return () => {
    for (const layer of layers) {
      map.off("mouseenter", layer, enter);
      map.off("mouseleave", layer, leave);
      map.off("click", layer, click);
    }
    leave();
  };
}

function focusOverview(map: Map, view: HeatmapView, event: MapLayerMouseEvent) {
  const point = event.features?.[0];
  if (point?.geometry.type !== "Point") return;
  const [longitude, latitude] = point.geometry.coordinates;
  const source = map.getSource<GeoJSONSource>(OVERVIEW_SOURCE);
  if (!source) return;
  const cluster = point.properties.cluster_id as unknown;
  const zoom =
    typeof cluster === "number"
      ? source.getClusterExpansionZoom(cluster)
      : Promise.resolve(OVERVIEW_FOCUS_ZOOM);
  view.focus(
    [longitude, latitude],
    zoom.then((value) =>
      Math.min(MAX_FOCUS_ZOOM, Math.max(OVERVIEW_FOCUS_ZOOM, value)),
    ),
  );
}
