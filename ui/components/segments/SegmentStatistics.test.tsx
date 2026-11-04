import { expect, test } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import SegmentStatistics from "./SegmentStatistics";

test("shows the published totals and personal best without deriving them from a page", () => {
  const html = renderToStaticMarkup(
    <SegmentStatistics
      statistics={{
        effort_count: 53,
        timed_effort_count: 51,
        best_seconds: 90,
        calculated_at: "2026-11-04T12:00:00Z",
      }}
    />,
  );
  for (const text of [
    "53 attempts",
    "51 timed",
    "Personal best: 1m 30s",
    "Last calculated",
    'dateTime="2026-11-04T12:00:00Z"',
  ])
    expect(html).toContain(text);
});

test("distinguishes an absent calculation from completed empty history", () => {
  expect(renderToStaticMarkup(<SegmentStatistics />)).toContain(
    "Not calculated yet.",
  );
  const html = renderToStaticMarkup(
    <SegmentStatistics
      statistics={{
        effort_count: 0,
        timed_effort_count: 0,
        best_seconds: null,
        calculated_at: "2026-11-04T12:00:00Z",
      }}
    />,
  );
  expect(html).toContain("0 attempts");
  expect(html).toContain("Personal best: --");
  expect(html).not.toContain("Not calculated yet");
});
