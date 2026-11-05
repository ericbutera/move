import { expect, test } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { expectMarkup } from "@/tests/markup";
import EffortAchievement from "./EffortAchievement";

test.each([
  [1, "PR"],
  [2, "2nd best"],
  [3, "3rd best"],
  [4, "Personal #4"],
  [10, "Personal #10"],
])("displays saved personal rank %s", (rank, label) => {
  expectMarkup(
    renderToStaticMarkup(<EffortAchievement rank={Number(rank)} />),
    [String(label), "Current rank in your segment history"],
  );
});

test.each([
  ["first", "First effort"],
  ["personal-best", "PR earned"],
  ["matched-best", "Matched PR earned"],
])("keeps earned %s visible beside current rank", (award, label) => {
  expectMarkup(
    renderToStaticMarkup(<EffortAchievement rank={2} award={award} />),
    ["2nd best", label, "Earned on this effort"],
  );
});

test("keeps an earned PR after the effort leaves the current top ten", () => {
  const html = renderToStaticMarkup(
    <EffortAchievement rank={11} award="personal-best" />,
  );
  expectMarkup(html, ["PR earned", "Earned on this effort"]);
  expect(html).not.toContain("Current rank");
});

test.each([null, 0, -1, 1.5, 11])(
  "does not invent an award for rank %s",
  (rank) => {
    expect(renderToStaticMarkup(<EffortAchievement rank={rank} />)).toBe("");
  },
);

test("does not display an unsupported earned award", () => {
  expect(
    renderToStaticMarkup(<EffortAchievement rank={null} award="constructor" />),
  ).toBe("");
});

test.each([
  [1, "amber"],
  [2, "slate"],
  [3, "orange"],
] as const)("shares medal color for current rank %s", (rank, color) => {
  const html = renderToStaticMarkup(<EffortAchievement rank={rank} />);
  expectMarkup(html, [
    "border-" + color + "-400",
    "dark:border-" + color + "-500",
  ]);
});
