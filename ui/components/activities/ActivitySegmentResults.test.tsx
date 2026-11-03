import { expect, test } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import ActivitySegmentResults from "./ActivitySegmentResults";
import { emptyActivityAnalysis } from "@/tests/fixtures/activityAnalysis";

test("pending matching does not claim a completed empty result", () => {
  const html = renderToStaticMarkup(
    <ActivitySegmentResults
      data={{ ...emptyActivityAnalysis, matching_ready: false }}
    />,
  );
  expect(html).toContain("Matching saved segments");
  expect(html).not.toContain("No matched segments");
});

test("completed empty matching shows the no-match result", () => {
  const html = renderToStaticMarkup(
    <ActivitySegmentResults data={emptyActivityAnalysis} />,
  );
  expect(html).not.toContain("Matching saved segments");
  expect(html).toContain("No matched segments");
});
