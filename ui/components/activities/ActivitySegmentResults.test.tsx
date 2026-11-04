import { expect, test } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import ActivitySegmentResults from "./ActivitySegmentResults";
import { emptyActivityAnalysis } from "@/tests/fixtures/activityAnalysis";

test("pending matching does not claim a completed empty result", () => {
  const html = renderToStaticMarkup(
    <ActivitySegmentResults
      data={{
        ...emptyActivityAnalysis,
        status: {
          ...emptyActivityAnalysis.status,
          segments: "pending",
          effort_views: "pending",
        },
      }}
    />,
  );
  expect(html).toContain("Preparing segment matching");
  expect(html).not.toContain("No matched segments");
});

test("completed empty matching shows the no-match result", () => {
  const html = renderToStaticMarkup(
    <ActivitySegmentResults data={emptyActivityAnalysis} />,
  );
  expect(html).not.toContain("Preparing segment matching");
  expect(html).toContain("No matched segments");
});
