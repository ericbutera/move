import { expect, test } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { segmentFixture } from "@/tests/fixtures/segment";
import SegmentProcessingNotice from "./SegmentProcessingNotice";

test.each(["pending", "failed", "cancelled"] as const)(
  "%s keeps completed results visible",
  (processing_status) => {
    const html = renderToStaticMarkup(
      <SegmentProcessingNotice
        segment={{ ...segmentFixture, processing_status }}
      />,
    );
    expect(html).toContain("Showing the last completed results.");
    expect(html).toContain(
      processing_status === "pending"
        ? "Matching activity history"
        : "Rebuild results",
    );
  },
);

test("completed empty results do not look pending", () => {
  expect(
    renderToStaticMarkup(<SegmentProcessingNotice segment={segmentFixture} />),
  ).toBe("");
});
