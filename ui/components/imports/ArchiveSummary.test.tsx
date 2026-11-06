import { renderToStaticMarkup } from "react-dom/server";
import { expect, test } from "vitest";
import ArchiveSummary from "./ArchiveSummary";
test("running counts describe discovered files rather than a final archive total", () => {
  const html = renderToStaticMarkup(
    <ArchiveSummary
      running
      summary={{
        total: 100,
        processed: 74,
        failed: 1,
        skipped: 10,
        errors: [],
      }}
    />,
  );
  expect(html).toContain("74 activities saved");
  expect(html).toContain("100 activity files found so far");
  expect(html).toContain("More may be found");
});
