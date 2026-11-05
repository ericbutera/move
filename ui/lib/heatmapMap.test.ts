import { afterEach, expect, test, vi } from "vitest";
import type { Map } from "maplibre-gl";
import { setHeatmapTiles } from "./heatmapMap";
vi.mock("./activityMap", () => ({ createRouteMap: vi.fn() }));
afterEach(() => vi.unstubAllGlobals());
function mapFixture() {
  vi.stubGlobal("window", { location: { origin: "https://move.test" } });
  const source = { setTiles: vi.fn() };
  const map = {
    getStyle: () => ({ layers: [{ id: "labels", type: "symbol" }] }),
    getSource: vi.fn().mockReturnValue(undefined),
    addSource: vi.fn(),
    addLayer: vi.fn(),
  };
  return { map, source, instance: map as unknown as Map };
}
test("refreshing saved tiles preserves the existing layer and its palette", () => {
  const { map, source, instance } = mapFixture();
  setHeatmapTiles(instance, "sport=ride", "pink");
  map.getSource.mockReturnValue(source);
  setHeatmapTiles(instance, "sport=ride", "pink");
  expect(map.addSource).toHaveBeenCalledOnce();
  expect(map.addLayer).toHaveBeenCalledOnce();
  expect(source.setTiles).toHaveBeenCalledWith([
    "https://move.test/api/maps/heatmap/tiles/{z}/{x}/{y}?sport=ride",
  ]);
});
