import { expect, test, vi } from "vitest";
import type { Map } from "maplibre-gl";
import { updateActivityOverlays } from "./activityMapLayers";
import { overlayFeatures } from "./activityMapOverlays";
test("selection updates the saved source without moving or replacing the map", () => {
  const source = { setData: vi.fn() },
    map = {
      getSource: vi.fn(() => source),
      addSource: vi.fn(),
      fitBounds: vi.fn(),
    };
  const data = overlayFeatures([]);
  updateActivityOverlays(map as unknown as Map, data);
  expect(source.setData).toHaveBeenCalledWith(data);
  expect(map.addSource).not.toHaveBeenCalled();
  expect(map.fitBounds).not.toHaveBeenCalled();
});

test("direction arrows remain above the colored split overlays", () => {
  const map = {
    getSource: vi.fn(),
    addSource: vi.fn(),
    addLayer: vi.fn(),
    getLayer: vi.fn(() => ({})),
    moveLayer: vi.fn(),
  };
  updateActivityOverlays(map as unknown as Map, overlayFeatures([]));
  expect(map.moveLayer).toHaveBeenCalledWith("route-arrows");
  expect(map.moveLayer.mock.invocationCallOrder[0]).toBeGreaterThan(
    map.addLayer.mock.invocationCallOrder.at(-1)!,
  );
});
