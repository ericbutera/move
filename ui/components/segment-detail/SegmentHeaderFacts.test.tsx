import { expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { segmentFixture } from "@/tests/fixtures/segment";
import SegmentHeaderFacts from "./SegmentHeaderFacts";
vi.mock("@/lib/unitPreferences", () => ({ useUnitSystem: () => "metric" }));
test("segment facts render saved net elevation and grade", () => {
  const html = renderToStaticMarkup(
    <SegmentHeaderFacts
      segment={{
        ...segmentFixture,
        elevation_change_m: -15,
        average_grade_percent: -13,
      }}
    />,
  );
  expect(html).toContain("-13.0% grade");
  expect(html).toContain("15 m elev");
});
test("missing endpoint heights leave measurements absent", () => {
  const html = renderToStaticMarkup(
    <SegmentHeaderFacts segment={segmentFixture} />,
  );
  expect(html).not.toContain("% grade");
  expect(html).not.toContain("elev</span>");
});
