import { expect, test } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { runRows } from "@/lib/activitySegments";
import { activityRunsFixture } from "@/tests/fixtures/activitySegments";
import ActivityRunMarker from "./ActivityRunMarker";
import ActivityRunTooltip from "./ActivityRunTooltip";
const row = runRows(activityRunsFixture, "last-effort")[0];
test.each([1, 3, 4, 78, null])(
  "chart preserves the earned PR independently of current rank %s",
  (rank) => {
    const html = renderToStaticMarkup(
      <svg>
        <ActivityRunMarker
          cx={100}
          cy={50}
          payload={{ ...row, effort: { ...row.effort, personal_rank: rank } }}
          stroke="#f43f5e"
        />
      </svg>,
    );
    expect(html).toContain('aria-label="PR earned"');
    expect(html).toContain('data-icon="medal"');
    expect(html).toContain("Fastest run today");
    expect(html).toContain('data-icon="rocket"');
    expect(html).not.toContain("Personal #");
  },
);
test("a current first place cannot invent a historical earned achievement", () => {
  const html = renderToStaticMarkup(
    <svg>
      <ActivityRunMarker
        cx={100}
        cy={50}
        payload={{
          ...row,
          isFastestOfDay: false,
          effort: {
            ...row.effort,
            personal_rank: 1,
            award: null,
            earned_personal_rank: null,
          },
        }}
        stroke="#f43f5e"
      />
    </svg>,
  );
  expect(html).toContain("<circle");
  expect(html).not.toContain("data-icon");
});
test("tooltip keeps the earned PR after a later effort moves it out of the top ten", () => {
  const html = renderToStaticMarkup(
    <ActivityRunTooltip
      active
      payload={[
        { payload: { ...row, effort: { ...row.effort, personal_rank: 78 } } },
      ]}
    />,
  );
  expect(html).toContain("Run 26");
  expect(html).toContain("Fastest run today");
  expect(html).toContain("PR");
  expect(html).not.toContain("Overall is your current rank");
});

test.each([4, 5, 6, 7, 8, 9, 10])(
  "chart keeps earned %sth when the current rank is 78",
  (rank) => {
    const html = renderToStaticMarkup(
      <svg>
        <ActivityRunMarker
          cx={100}
          cy={50}
          payload={{
            ...row,
            effort: {
              ...row.effort,
              personal_rank: 78,
              earned_personal_rank: rank,
              award: "top-ten",
            },
          }}
        />
      </svg>,
    );
    expect(html).toContain(`aria-label="${rank}th earned"`);
    expect(html).toContain('data-icon="trophy"');
    expect(html).not.toContain("Personal #78");
  },
);
