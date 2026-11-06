import { expect, test } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { effortAttempt } from "@/tests/fixtures/effort";
import SegmentOverallTable from "./SegmentOverallTable";

test("shows global riders and only links the viewer's private activity", () => {
  const html = renderToStaticMarkup(
    <SegmentOverallTable
      efforts={[
        {
          ...effortAttempt("mine"),
          athlete_name: "Alex",
          is_owner: true,
          overall_rank: 1,
        },
        { ...effortAttempt("theirs"), athlete_name: "Sam", overall_rank: 2 },
      ]}
    />,
  );
  expect(html).toContain("KOM");
  expect(html).toContain("Alex");
  expect(html).toContain("Sam");
  expect(html).toContain('href="/activities/mine"');
  expect(html).not.toContain('href="/activities/theirs"');
  expect(html).not.toContain("comparison");
  expect(html).not.toContain("Personal");
});
