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
    expectMarkup(html, [
      label,
      `border-${color}-400`,
      "Earned is the personal rank saved",
    ]);
  },
);
test.each([4, 5, 6, 7, 8, 9, 10])(
  "earned personal rank %s retains its individual ordinal",
  (rank) => {
    const html = renderToStaticMarkup(<EarnedEffortAward rank={rank} />);
    expectMarkup(html, [
      `${rank}th`,
      'data-icon="trophy"',
      "Earned is the personal rank saved",
    ]);
  },
);
test.each([null, 0, 11])(
  "unsupported earned rank %s does not invent an achievement",
  (rank) => {
    expect(renderToStaticMarkup(<EarnedEffortAward rank={rank} />)).toBe("");
  },
);

test.each(["first", "personal-best", "matched-best"])(
  "keeps saved %s visible without an explicit rank",
  (award) => {
    const html = renderToStaticMarkup(<EarnedEffortAward award={award} />);
    expectMarkup(html, [
      "PR",
      "Earned is the personal rank saved",
      "Later results do not erase it",
    ]);
  },
);

test("does not display an unsupported saved award", () => {
  expect(renderToStaticMarkup(<EarnedEffortAward award="constructor" />)).toBe(
    "",
  );
});
