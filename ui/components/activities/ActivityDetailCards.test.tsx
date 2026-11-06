import { expect, test } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import ActivityMetricsSummary from "./ActivityMetricsSummary";
import ActivityDataCard from "./ActivityDataCard";
import { activityDetailsFixture as activity } from "@/tests/fixtures/activity";

test("Bike detail cards display saved primary metrics and average/maximum readings", () => {
  const html = renderToStaticMarkup(
    <>
      <ActivityMetricsSummary activity={activity} />
      <ActivityDataCard activity={activity} />
    </>,
  );
  for (const text of [
    "Activity summary",
    "Activity data",
    "1.0 mi",
    "Avg",
    "Max",
    "130 bpm",
    "150 bpm",
    "Elapsed time",
  ])
    expect(html).toContain(text);
  expect(html).toContain("Relative effort");
});

test("detail labels the elapsed fallback without presenting it as moving time", () => {
  const html = renderToStaticMarkup(
    <ActivityMetricsSummary activity={activity} />,
  );
  expect(html).toContain("Elapsed time");
  expect(html).toContain("1m 00s");
  expect(html).not.toContain("Moving time");
});

test("activity data keeps recorded details without achievement highlights", () => {
  const html = renderToStaticMarkup(
    <ActivityDataCard
      activity={{
        ...activity,
        description: "Ride notes",
        achievement_count: 1,
        achievement_highlights: [
          {
            effort_id: "effort",
            segment_id: "segment",
            segment_title: "Podium climb",
            personal_rank: 1,
          },
        ],
      }}
    />,
  );
  expect(html).toContain("Ride notes");
  expect(html).toContain("130 bpm");
  expect(html).not.toContain("earned segment results");
  expect(html).not.toContain("Podium climb");
});
