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
  expect(html).not.toContain("Relative effort");
});

test("detail moving time remains unavailable when only elapsed time is known", () => {
  const html = renderToStaticMarkup(
    <ActivityMetricsSummary activity={activity} />,
  );
  expect(html).toContain("Moving time");
  expect(html).toContain("--");
  expect(html).not.toContain("1m 00s");
});
