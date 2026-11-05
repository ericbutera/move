import type { LayerSpecification, SymbolLayerSpecification } from "maplibre-gl";
export const OVERVIEW_SOURCE = "heatmap-overview";
export const OVERVIEW_CLUSTERS = "heatmap-overview-clusters";
export const OVERVIEW_SINGLES = "heatmap-overview-singles";
export const OVERVIEW_FOCUS_ZOOM = 8;
const labelLayout: SymbolLayerSpecification["layout"] = {
  "text-font": ["Noto Sans Bold"],
  "text-size": 14,
  "text-allow-overlap": true,
};
const labelPaint: SymbolLayerSpecification["paint"] = {
  "text-color": "#ffffff",
  "text-halo-color": "#083b83",
  "text-halo-width": 0.5,
};
const circlePaint = {
  "circle-opacity": 0.94,
  "circle-stroke-color": "#ffffff",
  "circle-stroke-width": 2,
};
export const overviewLayers: LayerSpecification[] = [
  {
    id: OVERVIEW_CLUSTERS,
    source: OVERVIEW_SOURCE,
    type: "circle",
    maxzoom: 7,
    filter: ["has", "point_count"],
    paint: {
      ...circlePaint,
      "circle-color": [
        "step",
        ["get", "point_count"],
        "#1265cc",
        10,
        "#0d4fa4",
        50,
        "#083b83",
      ],
      "circle-radius": ["step", ["get", "point_count"], 23, 10, 29, 50, 35],
    },
  },
  {
    id: "heatmap-overview-counts",
    source: OVERVIEW_SOURCE,
    type: "symbol",
    maxzoom: 7,
    filter: ["has", "point_count"],
    layout: {
      ...labelLayout,
      "text-field": ["get", "point_count_abbreviated"],
    },
    paint: labelPaint,
  },
  {
    id: OVERVIEW_SINGLES,
    source: OVERVIEW_SOURCE,
    type: "circle",
    maxzoom: 6,
    filter: ["!", ["has", "point_count"]],
    paint: { ...circlePaint, "circle-color": "#1265cc", "circle-radius": 20 },
  },
  {
    id: "heatmap-overview-single-counts",
    source: OVERVIEW_SOURCE,
    type: "symbol",
    maxzoom: 6,
    filter: ["!", ["has", "point_count"]],
    layout: { ...labelLayout, "text-field": "1" },
    paint: labelPaint,
  },
];
