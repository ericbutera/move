import { expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import type { ReactNode } from "react";
import { progressPlotPoints } from "@/lib/segmentProgress";
import { progressPointFixture } from "@/tests/fixtures/progress";
import ProgressPerformanceBackground from "./ProgressPerformanceBackground";
vi.mock("recharts", async (original) => ({
  ...(await original<typeof import("recharts")>()),
  usePlotArea: () => ({ x: 10, y: 10, width: 300, height: 200 }),
  useXAxisScale: () => () => 100,
  useYAxisScale: () => (value: number) => 210 - value,
  ZIndexLayer: ({ children }: { children: ReactNode }) => children,
}));
test("the supported Curve shapes produce real SVG fill and line paths", () => {
  const data = progressPlotPoints([progressPointFixture], "month");
  const html = renderToStaticMarkup(
    <svg>
      <ProgressPerformanceBackground data={data} />
    </svg>,
  );
  expect(html).toMatch(/<path[^>]+class="[^"]*progress-background-fill/);
  expect(html).toMatch(/<path[^>]+class="[^"]*progress-background-line/);
  expect(html).toContain('stop-color="#16a34a"');
  expect(html).toContain('pointer-events="none"');
  expect(html).not.toContain("NaN");
});
