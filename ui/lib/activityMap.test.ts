import { expect, test, vi } from "vitest";
import { AttributionControl } from "maplibre-gl";
import { MapFixture } from "@/tests/fixtures/map";
import { createRouteMap } from "./activityMap";
import { basemapStyle } from "./mapBasemap";
vi.mock("maplibre-gl", async () => {
  const { MapFixture: MockMap } = await import("@/tests/fixtures/map");
  return {
    Map: MockMap,
    AttributionControl: vi.fn(),
    NavigationControl: class {},
    ScaleControl: class {},
    setWorkerUrl: vi.fn(),
  };
});
test("restores route layers after a basemap change without resetting the camera", () => {
  const route = {
    parts: [
      {
        points: [
          { latitude: 40, longitude: -83 },
          { latitude: 41, longitude: -82 },
        ],
      },
    ],
  };
  const onLoad = vi.fn(),
    onError = vi.fn();
  const map = createRouteMap({} as HTMLDivElement, route, {
    theme: "light",
    onLoad,
    onError,
  }) as unknown as MapFixture;
  map.emit("style.load");
  map.emit("style.load");
  expect(map.addLayer.mock.lastCall?.[0]).toMatchObject({
    id: "route-arrows",
    type: "symbol",
    source: "activity-route",
    layout: {
      "symbol-placement": "line",
      "text-field": "▶",
      "text-keep-upright": false,
    },
  });
  expect(map.fitBounds).toHaveBeenCalledTimes(1);
  expect(map.addSource).toHaveBeenCalledTimes(2);
  expect(onLoad).toHaveBeenCalledTimes(2);
  map.emit("error");
  expect(onError).toHaveBeenCalledOnce();
});
test("uses theme-aware default maps and Bike basemap choices", () => {
  expect(basemapStyle("default", "dark")).toBe("/map-styles/fiord-v1.json");
  expect(basemapStyle("default", "light")).toBe(
    "/map-styles/route-light-v1.json",
  );
  expect(basemapStyle("topo", "dark")).toContain("liberty");
  expect(basemapStyle("street", "light")).toContain("positron");
  expect(basemapStyle("satellite", "dark")).toMatchObject({
    version: 8,
    sources: { satellite: { type: "raster" } },
  });
});

test("keeps attribution expanded at the bottom left", () => {
  const map = createRouteMap(
    {} as HTMLDivElement,
    { parts: [] },
    { theme: "light", onLoad: vi.fn(), onError: vi.fn() },
  ) as unknown as MapFixture;
  expect(AttributionControl).toHaveBeenCalledWith({ compact: false });
  expect(map.addControl).toHaveBeenCalledWith(
    expect.any(AttributionControl),
    "bottom-left",
  );
});
