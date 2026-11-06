import { expect, test } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import OverallRank from "./OverallRank";

test.each([
  [1, "KOM"],
  [2, "Overall #2"],
  [10, "Overall #10"],
])("renders saved global rank %s", (rank, label) => {
  const html = renderToStaticMarkup(<OverallRank rank={Number(rank)} />);
  expect(html).toContain(String(label));
  expect(html).not.toContain("Personal");
});
test.each([undefined, null, 0, 11, 1.5])(
  "does not invent a global rank for %s",
  (rank) => {
    expect(renderToStaticMarkup(<OverallRank rank={rank} />)).toBe("");
  },
);
test("preserves an earned KOM independently of current rank", () => {
  const html = renderToStaticMarkup(<OverallRank rank={1} earned />);
  expect(html).toContain("KOM");
  expect(html).toContain("later leaderboard changes do not erase it");
});
