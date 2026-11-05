import type {
  Map,
  RasterTileSource,
  RasterLayerSpecification,
} from "maplibre-gl";
import { createRouteMap } from "./activityMap";
import HeatmapNavigationControl from "./HeatmapNavigationControl";
import { locateOnMap } from "./heatmapMapActions";
import {
  heatmapPalette,
  heatmapPalettePaint,
  type HeatmapPaletteId,
} from "./heatmapColors";
export function createHeatmapMap(
  container: HTMLDivElement,
  theme: string,
  onError: () => void,
) {
  const map: Map = createRouteMap(
    container,
    { parts: [] },
    {
      theme,
      onError,
      onLoad: () => undefined,
      navigationPosition: "bottom-right",
      navigation: new HeatmapNavigationControl(() => locateOnMap(map, onError)),
    },
  );
  return map;
}
export function setHeatmapTiles(
  map: Map,
  query: string,
  color: HeatmapPaletteId,
) {
  // Basemap tile loading after a camera move does not prevent style updates.
  const style = map.getStyle();
  if (!style) return;
  const source = map.getSource("heatmap") as RasterTileSource | undefined;
  const tiles = [
    `${window.location.origin}/api/maps/heatmap/tiles/{z}/{x}/{y}?${query}`,
  ];
  if (source) {
    source.setTiles(tiles);
    return;
  }
  map.addSource("heatmap", {
    type: "raster",
    tiles,
    tileSize: 512,
    maxzoom: 20,
  });
  const before = style.layers?.find((layer) => layer.type === "symbol")?.id;
  map.addLayer(heatmapLayer(color), before);
}
function heatmapLayer(color: HeatmapPaletteId): RasterLayerSpecification {
  return {
    id: "heatmap",
    source: "heatmap",
    type: "raster",
    paint: {
      "raster-fade-duration": 0,
      "raster-resampling": "nearest",
      ...heatmapPalettePaint(heatmapPalette(color)),
    },
  };
}
export function setHeatmapColor(map: Map, color: HeatmapPaletteId) {
  if (!map.getLayer("heatmap")) return;
  const paint = heatmapPalettePaint(heatmapPalette(color));
  map.setPaintProperty(
    "heatmap",
    "raster-hue-rotate",
    paint["raster-hue-rotate"],
  );
  map.setPaintProperty("heatmap", "raster-contrast", paint["raster-contrast"]);
  map.setPaintProperty(
    "heatmap",
    "raster-brightness-max",
    paint["raster-brightness-max"],
  );
}
