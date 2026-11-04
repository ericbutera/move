import type { Map } from "maplibre-gl";
import { createRouteMap } from "./activityMap";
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
  return createRouteMap(
    container,
    { parts: [] },
    { theme, onError, onLoad: () => undefined },
  );
}
export function setHeatmapTiles(
  map: Map,
  query: string,
  color: HeatmapPaletteId,
) {
  // Basemap tile loading after a camera move does not prevent style updates.
  const style = map.getStyle();
  if (!style) return;
  if (map.getLayer("heatmap")) map.removeLayer("heatmap");
  if (map.getSource("heatmap")) map.removeSource("heatmap");
  const origin = window.location.origin;
  map.addSource("heatmap", {
    type: "raster",
    tiles: [`${origin}/api/maps/heatmap/tiles/{z}/{x}/{y}?${query}`],
    tileSize: 512,
    maxzoom: 20,
  });
  const before = style.layers?.find((layer) => layer.type === "symbol")?.id;
  map.addLayer(
    {
      id: "heatmap",
      source: "heatmap",
      type: "raster",
      paint: {
        "raster-fade-duration": 0,
        "raster-resampling": "nearest",
        ...heatmapPalettePaint(heatmapPalette(color)),
      },
    },
    before,
  );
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
