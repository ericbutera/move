import { beforeEach, expect, test, vi } from "vitest";
import { useHeatmapMap } from "./useHeatmapMap";
const mocks = vi.hoisted(() => ({
  tiles: vi.fn(),
  overview: vi.fn(),
  color: vi.fn(),
  map: {},
}));
vi.mock("react", () => ({ useEffect: (effect: () => void) => effect() }));
vi.mock("./useHeatmapInstance", () => ({
  useHeatmapInstance: () => ({ map: mocks.map }),
}));
vi.mock("./heatmapMap", () => ({
  setHeatmapTiles: mocks.tiles,
  setHeatmapColor: mocks.color,
}));
vi.mock("./heatmapOverview", () => ({
  setHeatmapOverview: mocks.overview,
  attachHeatmapOverview: vi.fn(),
}));
vi.mock("./heatmapCamera", () => ({
  savedCamera: () => true,
  positionHeatmap: vi.fn(),
}));
beforeEach(() => vi.clearAllMocks());
function useDrawHeatmap(pending: boolean) {
  useHeatmapMap(
    { query: "sport=ride", color: "pink", refreshedAt: 1, pending },
    {
      count: 1,
      pending: 0,
      west: null,
      south: null,
      east: null,
      north: null,
      locations: [],
    },
  );
}
test("tiles and overview change together after filtered metadata is ready", () => {
  useDrawHeatmap(true);
  expect(mocks.tiles).not.toHaveBeenCalled();
  expect(mocks.overview).not.toHaveBeenCalled();
  useDrawHeatmap(false);
  expect(mocks.tiles).toHaveBeenCalledOnce();
  expect(mocks.overview).toHaveBeenCalledOnce();
});
