import { expect, test } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import EffortAchievement from "./EffortAchievement";

test.each([
  [1, "PR"],
  [2, "Personal #2"],
  [10, "Personal #10"],
])("displays saved personal rank %s", (rank, label) => {
  expect(
    renderToStaticMarkup(<EffortAchievement rank={Number(rank)} />),
  ).toContain(String(label));
});

test("earned awards remain independent of current rank", () => {
  const html = renderToStaticMarkup(
    <EffortAchievement rank={11} award="personal-best" />,
  );
  expect(html).toContain("PR");
  expect(html).toContain("Earned on this effort");
});

test.each([null, 11])("does not invent an award for rank %s", (rank) => {
  expect(renderToStaticMarkup(<EffortAchievement rank={rank} />)).toBe("");
});
