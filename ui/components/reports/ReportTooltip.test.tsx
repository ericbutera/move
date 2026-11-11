import { expect, test } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import ReportTooltip from "./ReportTooltip";
import { sortReportTooltip } from "@/lib/reportTooltip";
import { findReport } from "@/lib/reports";
const row = {
  known: { ride: 2, run: 3, walk: 1, missing: 0 },
  activities: { ride: 3, run: 3, walk: 3, missing: 3 },
};
const payload = [
  {
    graphicalItemId: "ride",
    dataKey: "ride",
    name: "Ride",
    value: 1000,
    payload: row,
  },
  {
    graphicalItemId: "run",
    dataKey: "run",
    name: "Run",
    value: 2000,
    payload: row,
  },
  {
    graphicalItemId: "walk",
    dataKey: "walk",
    name: "Walk",
    value: 0,
    payload: row,
  },
  {
    graphicalItemId: "missing",
    dataKey: "missing",
    name: "Unavailable",
    payload: row,
  },
];
test("chart tooltip sorts values descending without mutating the source order", () => {
  expect(sortReportTooltip(payload).map((item) => item.name)).toEqual([
    "Run",
    "Ride",
    "Walk",
    "Unavailable",
  ]);
  expect(payload.map((item) => item.name)).toEqual([
    "Ride",
    "Run",
    "Walk",
    "Unavailable",
  ]);
  const html = renderToStaticMarkup(
    <ReportTooltip
      active
      payload={payload}
      label="2026-11-01"
      definition={findReport("total-distance")!}
      units="imperial"
    />,
  );
  expect(html.indexOf("Run")).toBeLessThan(html.indexOf("Ride"));
  expect(html.indexOf("Ride")).toBeLessThan(html.indexOf("Walk"));
  expect(html).toContain("2 of");
  expect(html).toContain("--");
});
test("equal readings keep their source order and inactive tooltips remain hidden", () => {
  expect(
    sortReportTooltip([
      { ...payload[0], value: 5 },
      { ...payload[1], value: 5 },
    ]).map((item) => item.name),
  ).toEqual(["Ride", "Run"]);
  expect(
    renderToStaticMarkup(
      <ReportTooltip
        payload={payload}
        definition={findReport("total-distance")!}
        units="imperial"
      />,
    ),
  ).toBe("");
});
