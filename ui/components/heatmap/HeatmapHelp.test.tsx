import { expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import HeatmapHelp from "./HeatmapHelp";
vi.mock("./HeatmapRebuild", () => ({
  default: () => <button>Rebuild saved maps</button>,
}));
vi.mock("@/lib/useHeatmapEmphasis", () => ({
  useHeatmapEmphasis: () => ({ value: 100 }),
}));

test("help groups the density legend, saved count and rebuild action", () => {
  const html = renderToStaticMarkup(<HeatmapHelp color="blue" count={12} />);
  expect(html).toContain("12 rides with routes");
  expect(html).toContain("Activities per path legend");
  expect(html).toContain("25+");
  expect(html).toContain("Rebuild saved maps");
});

test("Red heat explains the bright hotspots and uses the density colors in its legend", () => {
  const html = renderToStaticMarkup(<HeatmapHelp color="red-heat" />);
  expect(html).toContain("near-white for the busiest routes");
  expect(html).toContain("dark red outline");
  expect(html).toContain("rgb(120, 0, 24)");
  expect(html).toContain("rgb(255, 248, 231)");
});
