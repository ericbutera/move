import { expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import {
  progressPageFixture,
  progressPointFixture,
  progressState,
} from "@/tests/fixtures/progress";
import SegmentProgressResults from "./SegmentProgressResults";
vi.mock("./SegmentProgressChart", () => ({
  default: ({ points }: { points: unknown[] }) => (
    <div data-points={points.length}>Saved progress chart</div>
  ),
}));
test("all time retains saved winners, signed improvements and ride/effort links", () => {
  const html = renderToStaticMarkup(
    <SegmentProgressResults state={progressState()} id="segment" />,
  );
  for (const text of [
    "Saved progress chart",
    "Year",
    "Fastest",
    "YoY",
    "30s",
    "5.0s faster",
    "10.0s faster",
    "/activities/ride",
    "/segments/segment?efforts=effort",
  ])
    expect(html).toContain(text);
});
test("monthly detail retains every repeated effort and removes aggregate-only columns", () => {
  const data = {
    ...progressPageFixture,
    range: "month",
    grain: "effort",
    total: 2,
    points: [
      progressPointFixture,
      { ...progressPointFixture, effort_id: "second" },
    ],
  };
  const html = renderToStaticMarkup(
    <SegmentProgressResults state={progressState(data)} id="segment" />,
  );
  expect(html).toContain('data-points="2"');
  expect(html).toContain("efforts=second");
  expect(html).not.toContain("YoY");
  expect(html).not.toContain("Since first");
});
test.each([
  undefined,
  { ...progressPageFixture, calculated_at: null },
  { ...progressPageFixture, total: 0, points: [] },
])("loading/pending/empty states reserve chart and table height", (data) => {
  const state = progressState(data);
  if (data === undefined) {
    state.data = undefined;
    state.points = [];
    state.visible = [];
  }
  const html = renderToStaticMarkup(
    <SegmentProgressResults state={state} id="segment" />,
  );
  expect(html).toContain("h-80");
  expect(html).toContain("h-[28rem]");
  expect(html).not.toContain("Saved progress chart");
});
test("monthly winners keep their explanation in header help and use the flat report layout", () => {
  const state = progressState({
    ...progressPageFixture,
    range: "year",
    grain: "month",
  });
  const html = renderToStaticMarkup(
    <SegmentProgressResults state={state} id="segment" />,
  );
  expect(html).not.toContain(
    "Fastest recorded effort in each calendar period.",
  );
  expect(html).not.toContain("shadow");
  expect(html).not.toContain("card-body");
  expect(html).toContain("w-full min-w-0");
});
