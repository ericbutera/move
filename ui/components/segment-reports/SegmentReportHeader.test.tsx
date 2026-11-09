import { expect, test } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import SegmentReportHeader from "./SegmentReportHeader";
test.each(["analysis", "progress"] as const)(
  "uses shared card heading and accessible help for %s",
  (kind) => {
    const html = renderToStaticMarkup(<SegmentReportHeader kind={kind} />);
    expect(html).toContain("Segment " + kind + " details");
    expect(html).toContain("data-tip=");
    if (kind === "progress") {
      expect(html).toContain("circle-question");
      expect(html).toContain("Year shows monthly bests");
    }
  },
);
