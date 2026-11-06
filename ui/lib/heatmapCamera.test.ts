import { afterEach, expect, test, vi } from "vitest";
import type { Map } from "maplibre-gl";
import { initializeHeatmapCamera } from "./heatmapCamera";
const metadata = {
  count: 3,
  pending: 0,
  west: null,
  south: null,
  east: null,
  north: null,
  locations: [{ longitude: -86.1, latitude: 44.2 }],
};
afterEach(() => vi.unstubAllGlobals());
function fixture(search = "") {
  const location = new URL("https://move.test/heatmap" + search);
  const history = {
    state: {},
    replaceState: vi.fn((_state: unknown, _title: string, url: URL) => {
      location.href = url.href;
    }),
  };
  vi.stubGlobal(
    "window",
    Object.assign(new EventTarget(), { location, history }),
  );
  let camera = { center: [0, 0] as [number, number], zoom: 1 };
  const map = {
    jumpTo: vi.fn((next: typeof camera) => {
      camera = next;
    }),
    getCenter: () => ({ lng: camera.center[0], lat: camera.center[1] }),
    getZoom: () => camera.zoom,
    on: vi.fn(),
    off: vi.fn(),
  };
  const view = { locateInitially: vi.fn() };
  return { map, view, history, instance: map as unknown as Map };
}
test("a bare Maps visit requests location and retains rides as the fallback", () => {
  const { map, view, instance } = fixture();
  initializeHeatmapCamera(instance, metadata, view);
  expect(view.locateInitially).toHaveBeenCalledOnce();
  expect(map.jumpTo).toHaveBeenCalledWith({ center: [-86.1, 44.2], zoom: 13 });
});
test("an explicit saved camera wins over automatic browser location", () => {
  const { map, view, history, instance } = fixture(
    "?lng=-86.088618&lat=44.201253&zoom=13.00",
  );
  initializeHeatmapCamera(instance, metadata, view);
  expect(view.locateInitially).not.toHaveBeenCalled();
  expect(map.jumpTo).toHaveBeenCalledWith({
    center: [-86.088618, 44.201253],
    zoom: 13,
  });
  expect(history.replaceState).not.toHaveBeenCalled();
});
test("camera persistence skips identical views and detaches on removal", () => {
  const { map, view, history, instance } = fixture();
  const detach = initializeHeatmapCamera(instance, metadata, view);
  history.replaceState.mockClear();
  map.on.mock.calls[0][1]();
  expect(history.replaceState).not.toHaveBeenCalled();
  map.jumpTo({ center: [-85, 45], zoom: 14 });
  map.on.mock.calls[0][1]();
  expect(history.replaceState).toHaveBeenCalledOnce();
  detach();
  expect(map.off).toHaveBeenCalledWith("moveend", expect.any(Function));
});
