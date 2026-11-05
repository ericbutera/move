import type { StyleSpecification } from "maplibre-gl";
export const MAP_BASEMAPS = [
  { key: "default", label: "Map" },
  { key: "topo", label: "Topo" },
  { key: "street", label: "Street" },
  { key: "satellite", label: "Satellite" },
] as const;
export type MapBasemap = (typeof MAP_BASEMAPS)[number]["key"];
const SATELLITE_STYLE: StyleSpecification = {
  version: 8,
  sources: {
    satellite: {
      type: "raster",
      tiles: [
        "https://server.arcgisonline.com/ArcGIS/rest/services/World_Imagery/MapServer/tile/{z}/{y}/{x}",
      ],
      tileSize: 256,
      maxzoom: 19,
      attribution: "Imagery © Esri",
    },
  },
  layers: [
    {
      id: "background",
      type: "background",
      paint: { "background-color": "#d8ddd8" },
    },
    {
      id: "satellite",
      type: "raster",
      source: "satellite",
      paint: {
        "raster-saturation": -0.06,
        "raster-contrast": 0.05,
        "raster-brightness-min": 0.16,
        "raster-brightness-max": 0.94,
      },
    },
  ],
};
export function basemapStyle(
  basemap: MapBasemap,
  theme: string,
): string | StyleSpecification {
  if (basemap === "satellite") return SATELLITE_STYLE;
  if (basemap === "topo") return "https://tiles.openfreemap.org/styles/liberty";
  if (basemap === "street")
    return "https://tiles.openfreemap.org/styles/positron";
  return theme === "dark"
    ? "/map-styles/fiord-v1.json"
    : "/map-styles/route-light-v1.json";
}
