import { expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { SPLIT_COUNTS } from "@/lib/segmentSplits";
import SegmentSplitCounts from "./SegmentSplitCounts";
test("analysis offers only five or ten splits", () => {
  expect(SPLIT_COUNTS).toEqual([5, 10]);
  const html = renderToStaticMarkup(
    <SegmentSplitCounts value={5} change={vi.fn()} />,
  );
  expect(html).toContain("bg-blue-600");
  expect(html.match(/<button/g)).toHaveLength(2);
  expect(html).toContain('aria-pressed="true">5</button>');
  expect(html).toContain('aria-pressed="false">10</button>');
});
