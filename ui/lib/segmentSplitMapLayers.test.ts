import { expect, test, vi } from "vitest";
import type { Map } from "maplibre-gl";
import {
  splitMarkerFeatures,
  updateSplitMarkers,
  SPLIT_MARKERS,
} from "./segmentSplitMapLayers";
import { SPLIT_COUNTS } from "./segmentSplits";
const points = [0, 10, 20, 30, 40].map((distance_meters) => ({
  distance_meters,
  longitude: distance_meters / 100,
  latitude: 40,
  elevation_m: null,
}));
test.each(SPLIT_COUNTS)(
  "%s splits have one labeled circle at each midpoint",
  (count) => {
    const data = splitMarkerFeatures(points, count, 2);
    expect(data.features).toHaveLength(count);
    expect(data.features[0].geometry.coordinates[0]).toBeCloseTo(
      0.2 / count,
      12,
    );
    expect(data.features[0].geometry.coordinates[1]).toBe(40);
    expect(data.features[1].properties).toMatchObject({
      id: "2",
      label: "S2",
      color: "#f97316",
    });
    expect(splitMarkerFeatures([], count, 1).features).toEqual([]);
  },
);
test("split circles and labels update in place while preserving the map", () => {
  const source = { setData: vi.fn() };
  const map = { getSource: vi.fn(), addSource: vi.fn(), addLayer: vi.fn() };
  const data = splitMarkerFeatures(points, 5, 1);
  updateSplitMarkers(map as unknown as Map, data);
  expect(map.addSource).toHaveBeenCalledWith(SPLIT_MARKERS, {
    type: "geojson",
    data,
  });
  expect(map.addLayer.mock.calls[0][0]).toMatchObject({
    id: SPLIT_MARKERS,
    type: "circle",
    paint: {
      "circle-radius": 9,
      "circle-stroke-width": 1.5,
      "circle-stroke-color": "#ffffff",
    },
  });
  expect(map.addLayer.mock.calls[1][0]).toMatchObject({
    type: "symbol",
    layout: { "text-size": 9, "text-allow-overlap": true },
  });
  map.getSource.mockReturnValue(source);
  updateSplitMarkers(map as unknown as Map, data);
  expect(source.setData).toHaveBeenCalledWith(data);
  expect(map.addSource).toHaveBeenCalledOnce();
});
