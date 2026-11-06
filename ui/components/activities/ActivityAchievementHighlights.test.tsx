import { expect, test } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { activityFixture } from "@/tests/fixtures/activity";
import { expectMarkup } from "@/tests/markup";
import ActivityAchievementHighlights from "./ActivityAchievementHighlights";

test("compact chips retain the saved total when highlights are capped", () => {
  const html = renderToStaticMarkup(
    <ActivityAchievementHighlights
      activity={{
        ...activityFixture,
        achievement_count: 13,
        achievement_highlights: [
          {
            effort_id: "effort",
            segment_id: "segment",
            segment_title: "Connector",
            personal_rank: 1,
          },
        ],
      }}
    />,
  );
  expectMarkup(html, [
    "13 earned segment results",
    "+12 more",
    "Connector",
    "PR",
    "Earned on this activity",
  ]);
  expect(html).not.toContain("Last calculated");
});

test.each([undefined, 0])(
  "omits empty achievement chrome for %s awards",
  (count) => {
    expect(
      renderToStaticMarkup(
        <ActivityAchievementHighlights
          activity={{ ...activityFixture, achievement_count: count }}
        />,
      ),
    ).toBe("");
  },
);

test.each([
  [1, "PR", "amber"],
  [2, "2nd", "slate"],
  [3, "3rd", "orange"],
] as const)(
  "renders podium rank %s with its shared label and medal color",
  (rank, label, color) => {
    const html = renderToStaticMarkup(
      <ActivityAchievementHighlights
        activity={{
          ...activityFixture,
          achievement_count: 1,
          achievement_highlights: [
            {
              effort_id: "effort",
              segment_id: "segment",
              segment_title: "Connector",
              personal_rank: rank,
            },
          ],
        }}
      />,
    );
    expectMarkup(html, [
      label,
      "border-" + color + "-400",
      "dark:border-" + color + "-500",
      "/segments/segment?efforts=effort",
    ]);
  },
);

test.each([4, 5, 6, 7, 8, 9, 10])(
  "feed keeps the earned %sth place",
  (rank) => {
    const html = renderToStaticMarkup(
      <ActivityAchievementHighlights
        activity={{
          ...activityFixture,
          achievement_count: 1,
          achievement_highlights: [
            {
              effort_id: "effort",
              segment_id: "segment",
              segment_title: "Connector",
              personal_rank: rank,
            },
          ],
        }}
      />,
    );
    expectMarkup(html, [
      `${rank}th`,
      "Earned on this activity",
      "/segments/segment?efforts=effort",
    ]);
  },
);
