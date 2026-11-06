import { expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import HeatmapEmphasis from "./HeatmapEmphasis";
vi.mock("@/lib/useHeatmapEmphasis", () => ({
  useHeatmapEmphasis: () => ({ value: -50, setValue: vi.fn() }),
}));
test("the draggable emphasis setting exposes its anchors and current value", () => {
  const html = renderToStaticMarkup(<HeatmapEmphasis />);
  expect(html).toContain('for="heatmap-emphasis"');
  expect(html).toContain('type="range"');
  expect(html).toContain('min="-100"');
  expect(html).toContain('max="100"');
  expect(html).toContain('value="-50"');
  expect(html).toContain("Less ridden · 50%");
  expect(html).toContain("All equally");
  expect(html).toContain("More ridden");
});
