import { expect, test, vi } from "vitest";
import type { Map } from "maplibre-gl";
import { useSplitMapLayers } from "./useSplitMapLayers";
import { splitMarkerFeatures } from "./segmentSplitMapLayers";
const mocks = vi.hoisted(() => ({
  update: vi.fn(),
  cleanups: [] as (() => void)[],
}));
vi.mock("react", () => ({
  useEffectEvent: (callback: unknown) => callback,
  useEffect: (effect: () => (() => void) | void) => {
    const cleanup = effect();
    if (cleanup) mocks.cleanups.push(cleanup);
  },
}));
vi.mock("./segmentSplitMapLayers", async (original) => ({
  ...(await original<typeof import("./segmentSplitMapLayers")>()),
  updateSplitMarkers: mocks.update,
}));
test("split circles are restored after basemap changes and listeners are cleaned up", () => {
  const map = { getLayer: () => ({}), on: vi.fn(), off: vi.fn() },
    data = splitMarkerFeatures([], 5, 1);
  useSplitMapLayers(map as unknown as Map, data);
  expect(mocks.update).toHaveBeenCalledWith(map, data);
  map.on.mock.calls[0][1]();
  expect(mocks.update).toHaveBeenCalledTimes(2);
  mocks.cleanups.splice(0).forEach((cleanup) => cleanup());
  expect(map.off).toHaveBeenCalledWith("style.load", map.on.mock.calls[0][1]);
});
