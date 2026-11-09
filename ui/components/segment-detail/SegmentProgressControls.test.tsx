import { expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { progressState, progressPageFixture } from "@/tests/fixtures/progress";
import SegmentProgressControls from "./SegmentProgressControls";
import SegmentProgressPeriodControl from "./SegmentProgressPeriodControl";
import SegmentProgressStep from "./SegmentProgressStep";
test("quick ranges precede the right-aligned period selector without a date input", () => {
  const state = progressState();
  state.navigate = vi.fn();
  const html = renderToStaticMarkup(<SegmentProgressControls state={state} />);
  for (const label of [
    "All time",
    "Year",
    "6 months",
    "Month",
    "Week",
    "Day",
    "Previous period",
    "Next period",
  ])
    expect(html).toContain(label);
  expect(html).not.toContain("<input");
  expect(html).toContain("ml-auto");
  expect(html.indexOf("Progress time range")).toBeLessThan(
    html.indexOf("Progress period navigation"),
  );
  const buttons = SegmentProgressControls({ state }).props.children[0].props
    .children;
  buttons
    .find(
      (button: { props: { children: string } }) =>
        button.props.children === "Week",
    )
    .props.onClick();
  expect(state.navigate).toHaveBeenCalledWith("range", "week");
});
test.each([
  {
    range: "year",
    grain: "month",
    from: "2026-01-01",
    through: "2026-12-31",
    previous_date: "2025-01-01",
    next_date: "2027-01-01",
  },
  {
    range: "month",
    grain: "effort",
    from: "2026-11-01",
    through: "2026-11-30",
    previous_date: "2026-10-01",
    next_date: "2026-12-01",
  },
])(
  "$range navigation uses the saved previous/next dates and displays calendar dates",
  (period) => {
    const state = progressState({
      ...progressPageFixture,
      ...period,
    });
    state.navigate = vi.fn();
    const controls = SegmentProgressPeriodControl({ state });
    SegmentProgressStep(controls.props.children[0].props).props.onClick();
    expect(state.navigate).toHaveBeenLastCalledWith(
      "date",
      period.previous_date,
    );
    SegmentProgressStep(controls.props.children[2].props).props.onClick();
    expect(state.navigate).toHaveBeenLastCalledWith("date", period.next_date);
    const html = renderToStaticMarkup(
      <SegmentProgressPeriodControl state={state} />,
    );
    expect(html).toContain("2026");
    expect(html).not.toContain("12:00am");
  },
);
test("all-time and pending-period navigation stay disabled", () => {
  const state = progressState();
  const controls = SegmentProgressPeriodControl({ state });
  expect(controls.props.children[0].props.disabled).toBe(true);
  expect(controls.props.children[2].props.disabled).toBe(true);
  state.range = "year";
  state.query.isPlaceholderData = true;
  const pending = SegmentProgressPeriodControl({ state });
  expect(pending.props.children[0].props.disabled).toBe(true);
  expect(pending.props.children[2].props.disabled).toBe(true);
});
test("quick ranges and date navigation form separate joined groups", () => {
  const html = renderToStaticMarkup(
    <SegmentProgressControls state={progressState()} />,
  );
  expect(html.match(/class="join /g)).toHaveLength(2);
  expect(html).not.toContain("btn-ghost");
  const period = renderToStaticMarkup(
    <SegmentProgressPeriodControl state={progressState()} />,
  );
  expect(period.match(/class="join-item /g)).toHaveLength(3);
});
