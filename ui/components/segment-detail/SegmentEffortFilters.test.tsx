import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import SegmentEffortDatePresets from "./SegmentEffortDatePresets";
import SegmentEffortFilters from "./SegmentEffortFilters";

const dateRange = {
  from: "2024-02-26T00:00:00Z",
  to: "2024-03-04T00:00:00Z",
};

beforeEach(() => {
  vi.useFakeTimers();
  vi.setSystemTime(new Date("2024-02-29T12:00:00Z"));
});
afterEach(() => vi.useRealTimers());

test("personal views show all presets and both editable dates", () => {
  const html = renderToStaticMarkup(
    <SegmentEffortFilters
      sort="fastest"
      dateRange={dateRange}
      navigate={vi.fn()}
    />,
  );
  for (const label of ["Day", "Week", "Month", "Year"]) {
    expect(html).toContain(">" + label + "</button>");
  }
  expect(html).toMatch(/aria-pressed="true"[^>]*>Week<\/button>/);
  expect(html).toContain('value="2024-02-26"');
  expect(html).toContain('value="2024-03-04"');
});

test("a preset sends both dates in one change", () => {
  const change = vi.fn();
  const presets = SegmentEffortDatePresets({ ...dateRange, change });
  presets.props.children[2].props.onClick();
  expect(change).toHaveBeenCalledExactlyOnceWith({
    from: "2024-02-01T00:00:00.000Z",
    to: "2024-03-01T00:00:00.000Z",
  });
});

test("a custom date edit clears the pressed preset", () => {
  const html = renderToStaticMarkup(
    <SegmentEffortDatePresets
      {...dateRange}
      from="2024-02-27T00:00:00Z"
      change={vi.fn()}
    />,
  );
  expect(html.match(/aria-pressed="false"/g)).toHaveLength(4);
});

test("the all-time overall view hides the date controls", () => {
  const html = renderToStaticMarkup(
    <SegmentEffortFilters
      sort="overall"
      dateRange={dateRange}
      navigate={vi.fn()}
    />,
  );
  expect(html).not.toContain("Current date ranges");
  expect(html).not.toContain('type="date"');
});
