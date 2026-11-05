import type { MapRegions } from "@/lib/mapRegionGeometry";
function square(west: number, south: number, size: number) {
  return [
    [west, south],
    [west + size, south],
    [west + size, south + size],
    [west, south + size],
    [west, south],
  ];
}
export const islandRegions: MapRegions = {
  type: "FeatureCollection",
  features: [
    {
      type: "Feature",
      properties: { name: "Islands" },
      geometry: {
        type: "MultiPolygon",
        coordinates: [[square(0, 0, 4), square(1, 1, 1)], [square(10, 10, 2)]],
      },
    },
  ],
};
export const datelineRegion: MapRegions = {
  type: "FeatureCollection",
  features: [
    {
      type: "Feature",
      properties: { name: "Dateline" },
      geometry: {
        type: "MultiPolygon",
        coordinates: [[square(170, 0, 5)], [square(-175, 0, 5)]],
      },
    },
  ],
};
