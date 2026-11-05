import { expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import SegmentBuilderBoundary from "./SegmentBuilderBoundary";
test("boundary controls expose named point adjustments and a bounded slider", () => {
  const html = renderToStaticMarkup(
    <SegmentBuilderBoundary
      label="Start point"
      tone="bg-success"
      value={0}
      min={0}
      max={8}
      change={vi.fn()}
    />,
  );
  for (const label of [
    "Move start point backward one point",
    "Move start point forward one point",
    'type="range"',
    'max="8"',
    'disabled=""',
  ])
    expect(html).toContain(label);
});
