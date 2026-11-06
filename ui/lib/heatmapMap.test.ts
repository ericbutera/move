import { afterEach, expect, test, vi } from "vitest";
import type { Map } from "maplibre-gl";
import { setHeatmapColor, setHeatmapTiles } from "./heatmapMap";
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
    getLayer: vi.fn().mockReturnValue({}),
    setPaintProperty: vi.fn(),
  };
  return { map, source, instance: map as unknown as Map };
}
test("heatmap paints above basemap labels and refreshes without replacing its layer", () => {
  const { map, source, instance } = mapFixture();
  setHeatmapTiles(instance, "sport=ride", "pink");
  map.getSource.mockReturnValue(source);
  setHeatmapTiles(instance, "sport=ride", "pink");
  expect(map.addSource).toHaveBeenCalledOnce();
  expect(map.addLayer).toHaveBeenCalledExactlyOnceWith(
    expect.objectContaining({ id: "heatmap" }),
  );
  expect(map.addLayer.mock.calls[0][0].paint["raster-resampling"]).toBe(
    "linear",
  );
  expect(source.setTiles).toHaveBeenCalledWith([
    "https://move.test/api/maps/heatmap/tiles/{z}/{x}/{y}?sport=ride",
  ]);
});

test("palette changes apply and reset saturation without rebuilding map layers", () => {
  const { map, instance } = mapFixture();
  setHeatmapColor(instance, "charcoal");
  expect(map.setPaintProperty).toHaveBeenCalledWith(
    "heatmap",
    "raster-saturation",
    -1,
  );
  expect(map.setPaintProperty).toHaveBeenCalledWith(
    "heatmap",
    "raster-brightness-max",
    1,
  );
  setHeatmapColor(instance, "pink");
  expect(map.setPaintProperty).toHaveBeenCalledWith(
    "heatmap",
    "raster-saturation",
    0,
  );
  expect(map.addLayer).not.toHaveBeenCalled();
});
