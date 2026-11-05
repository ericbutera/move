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
