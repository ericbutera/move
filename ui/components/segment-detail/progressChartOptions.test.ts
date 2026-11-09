import { expect, test } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { createElement } from "react";
import { DefaultTooltipContent } from "recharts";
import { progressPointFixture } from "@/tests/fixtures/progress";
import { progressTooltip } from "./progressChartOptions";
test("hover shows the actual effort time and its saved full-history percentile", () => {
  const bucket = Date.parse("2026-01-01");
  const label = progressTooltip.labelFormatter(bucket, [
    { payload: progressPointFixture },
  ]);
  const html = renderToStaticMarkup(label);
  expect(html).toContain("January 5, 2026 7:05pm");
  expect(html).not.toContain("12:00am");
  expect(html).toContain("Percentile: 50");
  expect(progressTooltip.labelFormatter(bucket, [])).toBeNull();
});
test.each([0, 100])(
  "hover retains a saved %s percentile without inventing missing values",
  (percentile) => {
    const label = progressTooltip.labelFormatter(undefined, [
      { payload: { ...progressPointFixture, percentile } },
    ]);
    expect(renderToStaticMarkup(label)).toContain("Percentile: " + percentile);
    const pending = progressTooltip.labelFormatter(undefined, [
      { payload: { ...progressPointFixture, percentile: null } },
    ]);
    expect(renderToStaticMarkup(pending)).not.toContain("Percentile:");
  },
);
test("scatter hover suppresses the date coordinate and formats only the effort duration", () => {
  expect(
    progressTooltip.formatter(Date.parse("2026-01-01"), "Date"),
  ).toBeNull();
  expect(progressTooltip.formatter(30, "Time")).toEqual(["30s", "Time"]);
});
test("the percentile label fits inside the chart library's native tooltip paragraph", () => {
  const html = renderToStaticMarkup(
    createElement(DefaultTooltipContent, {
      ...progressTooltip,
      label: "effort",
      payload: [
        {
          graphicalItemId: "effort",
          name: "Time",
          value: 30,
          payload: progressPointFixture,
        },
      ],
      accessibilityLayer: false,
    }),
  );
  expect(html).toContain("Percentile: 50");
  expect(html).toContain("January 5, 2026 7:05pm");
  expect(html).toMatch(/<p[^>]*><span/);
});
