import { expect, test } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { expectMarkup } from "@/tests/markup";
import CurrentPersonalRank from "./CurrentPersonalRank";

test.each([
  [1, "PR"],
  [2, "2nd best"],
  [3, "3rd best"],
  [4, "Personal #4"],
  [10, "Personal #10"],
])("displays saved personal rank %s", (rank, label) => {
  expectMarkup(
    renderToStaticMarkup(<CurrentPersonalRank rank={Number(rank)} />),
    [
      String(label),
      "Overall is your current rank",
      "can change when you record more efforts",
    ],
  );
});

test.each([null, 0, -1, 1.5, 11])(
  "does not invent a badge for rank %s",
  (rank) => {
    expect(renderToStaticMarkup(<CurrentPersonalRank rank={rank} />)).toBe("");
  },
);

test.each([
  [1, "amber"],
  [2, "slate"],
  [3, "orange"],
] as const)("shares medal color for current rank %s", (rank, color) => {
  const html = renderToStaticMarkup(<CurrentPersonalRank rank={rank} />);
  expectMarkup(html, [
    "border-" + color + "-400",
    "dark:border-" + color + "-500",
  ]);
});
