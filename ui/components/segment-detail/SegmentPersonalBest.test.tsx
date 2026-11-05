import { expect, test } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { segmentFixture } from "@/tests/fixtures/segment";
import { expectMarkup } from "@/tests/markup";
import SegmentPersonalBest from "./SegmentPersonalBest";

test("reads the published personal best and totals", () => {
  expect(
    renderToStaticMarkup(
      <SegmentPersonalBest statistics={segmentFixture.statistics} />,
    ),
  ).not.toContain("KOM");
  expectMarkup(
    renderToStaticMarkup(
      <SegmentPersonalBest statistics={segmentFixture.statistics} />,
    ),
    ["Your PR 1m 30s", "51 timed efforts", "Your segment history"],
  );
});

test("keeps unavailable and completed empty history distinct", () => {
  expect(renderToStaticMarkup(<SegmentPersonalBest />)).toContain(
    "Waiting for matched efforts",
  );
  const empty = {
    ...segmentFixture.statistics!,
    effort_count: 0,
    timed_effort_count: 0,
    best_seconds: null,
  };
  expectMarkup(
    renderToStaticMarkup(<SegmentPersonalBest statistics={empty} />),
    ["Your PR --", "0 timed efforts"],
  );
});
