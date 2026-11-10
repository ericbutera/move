import { expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import ReportHeader from "./ReportHeader";
import ReportFilters from "./ReportFilters";
import ReportMetric from "./ReportMetric";
import ReportLegend from "./ReportLegend";
import { findReport } from "@/lib/reports";
import type { ReportState } from "@/lib/useReport";
const state = {
  filters: {
    sports: [],
    interval: "year",
    time_basis: "moving",
    start_date: "",
    end_date: "",
  },
  range: "all",
  setFilters: vi.fn(),
  setRange: vi.fn(),
  selectRange: vi.fn(),
  apply: vi.fn(),
  clear: vi.fn(),
} as unknown as ReportState;
test("report header uses shared help and a labeled icon-only export action", () => {
  const definition = findReport("summary")!;
  const html = renderToStaticMarkup(
    <ReportHeader
      definition={definition}
      filters={{ report: "summary" }}
      disabled={false}
    />,
  );
  expect(html).toContain('aria-label="About Summary"');
  expect(html).toContain('data-tip="Yearly distance');
  expect(html).toContain('aria-label="Export CSV"');
  expect(html).toContain('data-icon="download"');
  expect(html).toContain("btn-ghost btn-sm btn-square");
  expect(html).not.toMatch(/<p[ >]/);
  expect(html).not.toContain(">Export CSV<");
});
test("reports reuse the grid toolbar, DaisyUI fields, and multi-type dropdown", () => {
  const html = renderToStaticMarkup(<ReportFilters state={state} />);
  expect(html).toContain("bg-base-200/50");
  expect(html).toContain("md:grid-cols-3");
  expect(html).toContain("fieldset-legend");
  expect(html).toContain("dropdown-content");
  expect(html).toContain("checkbox checkbox-sm");
  expect(html).toContain(">Search<");
  expect(html).toContain(">Clear<");
  expect(html).toContain('aria-label="Activity time"');
});
test("metric coverage stays accessible through the shared help icon", () => {
  const html = renderToStaticMarkup(
    <ReportMetric
      label="Distance"
      metric={{ value: 1609.344, known: 1 }}
      kind="distance"
      total={2}
      units="imperial"
    />,
  );
  expect(html).toContain("1.00 mi");
  expect(html).toContain('data-tip="1 of 2 activities with data"');
  expect(html).toContain('aria-label="Distance data coverage"');
  expect(html).not.toContain(">1 of 2 activities with data<");
});

test("legend keeps long activity names in a single scrollable row", () => {
  const sports = [
    "hike",
    "indoor_trainer_ride",
    "mountain_bike",
    "ride",
    "road_ride",
    "run",
    "unknown",
    "virtual_ride",
    "walk",
  ];
  const html = renderToStaticMarkup(<ReportLegend sports={sports} />);
  expect(html).toContain('aria-label="Chart legend"');
  expect(html).toContain("overflow-x-auto");
  expect(html).toContain("whitespace-nowrap");
  expect(html.match(/<li /g)).toHaveLength(9);
  expect(html).toContain("Indoor trainer ride");
});
