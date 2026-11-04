import { expect, test } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { activityFixture } from "@/tests/fixtures/activity";
import ActivityAchievementHighlights from "./ActivityAchievementHighlights";

test("shows the generated total instead of counting the capped highlights", () => {
  const html = renderToStaticMarkup(
    <ActivityAchievementHighlights
      activity={{
        ...activityFixture,
        achievement_count: 13,
        achievements_calculated_at: "2026-11-04T12:00:00Z",
        achievement_highlights: [
          {
            effort_id: "effort",
            segment_id: "segment",
            segment_title: "Connector",
            kind: "personal-best",
          },
        ],
      }}
    />,
  );
  for (const value of [
    "13 earned achievements",
    "Showing 1",
    "Connector",
    "PR",
    "Last calculated",
  ])
    expect(html).toContain(value);
});

test("distinguishes uncalculated achievements from completed zero awards", () => {
  expect(
    renderToStaticMarkup(
      <ActivityAchievementHighlights activity={activityFixture} />,
    ),
  ).toContain("Achievements not calculated yet");
  const html = renderToStaticMarkup(
    <ActivityAchievementHighlights
      activity={{
        ...activityFixture,
        achievement_count: 0,
      }}
    />,
  );
  expect(html).toContain("0 earned achievements");
  expect(html).not.toContain("not calculated");
});
