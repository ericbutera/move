import { expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import SegmentSplitMap from "./SegmentSplitMap";
import SegmentSplitCounts from "./SegmentSplitCounts";
vi.mock("next/dynamic", () => ({ default: () => () => <div>Map canvas</div> }));
test("reserves map height with the split control at the bottom right before the route arrives", () => {
  const html = renderToStaticMarkup(
    <SegmentSplitMap
      points={[]}
      count={5}
      loading
      controls={{ active: 1, hover: vi.fn(), select: vi.fn() }}
    >
      <SegmentSplitCounts value={5} change={vi.fn()} />
    </SegmentSplitMap>,
  );
  for (const text of [
    "h-96",
    "bottom-3 right-3",
    "bg-white",
    "btn-primary",
    "Number of splits",
  ])
    expect(html).toContain(text);
  expect(html).not.toContain("Map canvas");
  expect(html).not.toContain("unavailable");
});
