import { afterEach, expect, test, vi } from "vitest";
import type { Map } from "maplibre-gl";
import { routeEndpointMarkers } from "./routeMapEndpoints";
const markers = vi.hoisted(() => ({ positions: vi.fn(), remove: vi.fn() }));
vi.mock("maplibre-gl", () => ({
  Marker: class {
    setLngLat(value: number[]) {
      markers.positions(value);
      return this;
    }
    addTo() {
      return this;
    }
    remove = markers.remove;
  },
}));
afterEach(() => {
  vi.unstubAllGlobals();
  vi.clearAllMocks();
});
test("multipart routes show only their outer endpoints and remove both markers", () => {
  vi.stubGlobal("document", {
    createElement: () => ({ setAttribute: vi.fn() }),
  });
  const cleanup = routeEndpointMarkers({} as Map, {
    parts: [
      { points: [{ longitude: 1, latitude: 2 }] },
      {
        points: [
          { longitude: 3, latitude: 4 },
          { longitude: 5, latitude: 6 },
        ],
      },
    ],
  });
  expect(markers.positions.mock.calls).toEqual([[[1, 2]], [[5, 6]]]);
  cleanup?.();
  expect(markers.remove).toHaveBeenCalledTimes(2);
});
test("an empty route creates no endpoint markers", () => {
  expect(routeEndpointMarkers({} as Map, { parts: [] })).toBeUndefined();
  expect(markers.positions).not.toHaveBeenCalled();
});
