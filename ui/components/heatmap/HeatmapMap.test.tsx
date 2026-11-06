import { expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import HeatmapMap from "./HeatmapMap";

vi.mock("@/lib/useHeatmapTileQuery", () => ({
  useHeatmapTileQuery: (query: string) => query,
}));
vi.mock("@/lib/useHeatmapMap", () => ({
  useHeatmapMap: () => ({ ref: { current: null }, error: false }),
}));
vi.mock("./HeatmapToolbar", () => ({ default: () => null }));

test("the map fills its panel despite MapLibre's relative-position rule", () => {
  const props = {
    state: {
      tileQuery: "sport=ride",
      query: { dataUpdatedAt: 1, isPlaceholderData: false },
    },
    palette: { color: "blue", setColor: vi.fn() },
    metadata: {
      count: 1,
      pending: 0,
      west: -87,
      south: 44,
      east: -86,
      north: 45,
    },
  } as unknown as Parameters<typeof HeatmapMap>[0];
  const html = renderToStaticMarkup(<HeatmapMap {...props} />);
  expect(html).toContain('aria-label="Your cycling heatmap"');
  expect(html).toContain('style="position:absolute;inset:0"');
});
