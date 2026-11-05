import { expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import type { useHeatmapFilters } from "@/lib/useHeatmapFilters";
import HeatmapResults from "./HeatmapResults";
vi.mock("./HeatmapMap", () => ({ default: () => <div>Saved heatmap</div> }));
function results(count: number, pending: number, isError = false) {
  const state = {
    query: {
      data: {
        count,
        pending,
        west: null,
        south: null,
        east: null,
        north: null,
      },
      isPending: false,
      isError,
      dataUpdatedAt: 100,
      refetch: vi.fn(),
    },
    tileQuery: "",
  } as unknown as ReturnType<typeof useHeatmapFilters>;
  return renderToStaticMarkup(
    <HeatmapResults
      state={state}
      palette={{ color: "blue", setColor: vi.fn() }}
    />,
  );
}
test("preparing contributions are not labelled ineligible", () => {
  expect(results(0, 2)).toContain("2 preparing");
  expect(results(0, 2)).not.toContain("No eligible rides");
  expect(results(0, 0)).toContain("No eligible rides");
});
test("a refresh failure retains the last saved map and offers retry", () => {
  const html = results(1, 0, true);
  expect(html).toContain("Saved heatmap");
  expect(html).toContain("Retry");
});
