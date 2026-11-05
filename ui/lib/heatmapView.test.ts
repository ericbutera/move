import { deferred } from "@/tests/deferred";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import type { Map } from "maplibre-gl";
import { currentMapLocation } from "./mapLocation";
import { locateMapRegion } from "./mapRegions";
import { createHeatmapView } from "./heatmapView";
vi.mock("./mapLocation", () => ({ currentMapLocation: vi.fn() }));
vi.mock("./mapRegions", () => ({ locateMapRegion: vi.fn() }));
beforeEach(() => vi.resetAllMocks());
afterEach(() => vi.unstubAllGlobals());
function fixture() {
  vi.stubGlobal("window", new EventTarget());
  const map = {
    on: vi.fn(),
    once: vi.fn(),
    off: vi.fn(),
    fitBounds: vi.fn(),
    jumpTo: vi.fn(),
  };
  const error = vi.fn();
  return { map, error, view: createHeatmapView(map as unknown as Map, error) };
}
test("Region fits the containing state without a backend request", async () => {
  const { map, view } = fixture();
  vi.mocked(currentMapLocation).mockResolvedValue([-85, 45]);
  vi.mocked(locateMapRegion).mockResolvedValue({
    name: "Michigan",
    bounds: [-90, 42, -82, 49],
  });
  view.request("region");
  await vi.waitFor(() =>
    expect(map.fitBounds).toHaveBeenCalledWith(
      [
        [-90, 42],
        [-82, 49],
      ],
      { padding: 50, maxZoom: 14, duration: 0 },
    ),
  );
});
test("a newer Full action prevents late location work from moving the map", async () => {
  const { map, view } = fixture();
  const pending = deferred<[number, number]>();
  vi.mocked(currentMapLocation).mockReturnValue(pending.promise);
  view.request("region");
  view.request("full", {
    count: 1,
    pending: 0,
    west: -90,
    south: 42,
    east: -82,
    north: 49,
  });
  pending.resolve([-85, 45]);
  await pending.promise;
  expect(map.fitBounds).toHaveBeenCalledOnce();
  expect(locateMapRegion).not.toHaveBeenCalled();
});
test("gestures cancel pending region work and active failures remain visible", async () => {
  const { map, error, view } = fixture();
  vi.mocked(currentMapLocation).mockRejectedValue(new Error("denied"));
  view.request("region");
  await vi.waitFor(() => expect(error).toHaveBeenLastCalledWith(true));
  const pending = deferred<[number, number]>();
  vi.mocked(currentMapLocation).mockReturnValue(pending.promise);
  view.request("region");
  map.on.mock.calls[0][1]({ originalEvent: new Event("pointerdown") });
  pending.resolve([-85, 45]);
  await pending.promise;
  expect(locateMapRegion).not.toHaveBeenCalled();
  expect(error).toHaveBeenLastCalledWith(false);
});

test("a newer camera action cancels pending cluster expansion", async () => {
  const { map, view } = fixture();
  const zoom = deferred<number>();
  view.focus([-85, 45], zoom.promise);
  view.request("full");
  zoom.resolve(8);
  await zoom.promise;
  expect(map.jumpTo).not.toHaveBeenCalled();
});
test("selecting an overview location focuses its routes", async () => {
  const { map, view } = fixture();
  view.focus([-85, 45], Promise.resolve(8));
  await vi.waitFor(() =>
    expect(map.jumpTo).toHaveBeenCalledWith({ center: [-85, 45], zoom: 8 }),
  );
});
