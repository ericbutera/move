import { expect, test } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import ReportSummary from "./ReportSummary";
import ReportOverview from "./ReportOverview";
import ReportsNav from "./ReportsNav";
import { findReport, type ReportData } from "@/lib/reports";
const missing = { value: null, known: 0 };
const totals = {
  activities: 2,
  distance: { value: 3218.688, known: 2 },
  average_distance: { value: 1609.344, known: 2 },
  ascent: missing,
  time: { value: 7200, known: 1 },
  average_hr: missing,
  max_hr: missing,
};
const data = {
  totals,
  years: [{ year: 2026, ...totals }],
  time_basis: "moving",
  timezone: "America/Detroit",
  undated: 1,
} as ReportData;
test("yearly summary displays API averages, explicit moving time and metric coverage", () => {
  const html = renderToStaticMarkup(
    <ReportSummary data={data} units="imperial" />,
  );
  expect(html).toContain("1.00 mi");
  expect(html).toContain("2.00 mi");
  expect(html).toContain("Moving time");
  expect(html).toContain("2:00:00");
  expect(html).toContain("1 of 2 activities with data");
  expect(html).toContain("--");
});
test("overview explains missing data and undated exclusions", () => {
  const html = renderToStaticMarkup(
    <ReportOverview
      data={data}
      definition={findReport("summary")!}
      units="imperial"
    />,
  );
  expect(html).toContain("undated activities excluded");
  expect(html).toContain("America/Detroit");
  expect(html).toContain('data-tip="Dates use America/Detroit. Missing values');
  expect(html).not.toMatch(/<p[ >]/);
});
test("reports sidebar links every requested report and marks the current page", () => {
  const html = renderToStaticMarkup(<ReportsNav selected="summary" />);
  expect(html).toContain('href="/reports/summary"');
  expect(html).toContain('href="/reports/total-ascent"');
  expect(html).toContain('aria-current="page"');
});
