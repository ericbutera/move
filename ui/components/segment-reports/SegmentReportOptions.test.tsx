import { expect, test } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { segmentFixture } from "@/tests/fixtures/segment";
import { expectMarkup } from "@/tests/markup";
import SegmentReportOptions from "./SegmentReportOptions";
test("a selected segment remains available while browsing another page", () => {
  const html = renderToStaticMarkup(
    <SegmentReportOptions
      selected={segmentFixture}
      segments={[{ ...segmentFixture, id: "other", statistics: undefined }]}
    />,
  );
  expectMarkup(html, [
    'value="segment"',
    'value="other" disabled=""',
    "51 timed efforts",
  ]);

  expect(html.match(/<option/g)).toHaveLength(2);
});
test("the current page does not duplicate its selected option", () => {
  const html = renderToStaticMarkup(
    <SegmentReportOptions
      selected={segmentFixture}
      segments={[segmentFixture]}
    />,
  );
  expect(html.match(/value="segment"/g)).toHaveLength(1);
});
