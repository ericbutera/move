import { expect, test } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import EarnedEffortAward from "./EarnedEffortAward";
import { expectMarkup } from "@/tests/markup";
test.each([
  [1, "PR", "amber"],
  [2, "2nd", "slate"],
  [3, "3rd", "orange"],
] as const)(
  "earned personal rank %s retains its podium label and color",
  (rank, label, color) => {
    const html = renderToStaticMarkup(<EarnedEffortAward rank={rank} />);
    expectMarkup(html, [label, `border-${color}-400`, "Earned on this effort"]);
  },
);
test.each([4, 5, 6, 7, 8, 9, 10])(
  "earned personal rank %s retains its individual ordinal",
  (rank) => {
    const html = renderToStaticMarkup(<EarnedEffortAward rank={rank} />);
    expectMarkup(html, [
      `${rank}th`,
      'data-icon="trophy"',
      "Earned on this effort",
    ]);
  },
);
test.each([null, 0, 11])(
  "unsupported earned rank %s does not invent an achievement",
  (rank) => {
    expect(renderToStaticMarkup(<EarnedEffortAward rank={rank} />)).toBe("");
  },
);
