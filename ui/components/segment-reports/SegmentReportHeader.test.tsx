import { expect, test } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import SegmentReportHeader from "./SegmentReportHeader";
test.each(["analysis", "progress"] as const)(
  "uses shared card heading and accessible help for %s",
  (kind) => {
    const html = renderToStaticMarkup(<SegmentReportHeader kind={kind} />);
    expect(html).toContain("Segment " + kind + " details");
    expect(html).toContain("Choose one of your segments with recorded efforts");
  },
);
