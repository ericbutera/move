import { expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import ActivityListItem from "./ActivityListItem";
import ActivitySportMenu from "./ActivitySportMenu";
import { activityFixture as activity } from "@/tests/fixtures/activity";
vi.mock("@/lib/useApi", () => ({
  useApi: () => ({ useQuery: () => ({ data: undefined, isPending: false }) }),
}));

test("activity list card displays route status, metadata and five labeled metrics", () => {
  const html = renderToStaticMarkup(<ActivityListItem activity={activity} />);
  for (const text of [
    "Morning ride",
    "Asheville",
    "No route",
    "Distance",
    "Average speed",
    "Elevation gain",
    "Elapsed time",
    "Average heart rate",
  ])
    expect(html).toContain(text);
  expect(html).toContain("/activities/ride");
  expect(html.match(/<dt /g)).toHaveLength(5);
  expect(html.match(/<dd /g)).toHaveLength(5);
});

test("sport menu includes icon choices and marks the selected option", () => {
  const html = renderToStaticMarkup(
    <ActivitySportMenu value="mountain_bike" onChange={() => undefined} />,
  );
  expect(html).toContain("All activity types");
  expect(html).toContain("Mountain bike");
  expect(html).toContain('aria-checked="true"');
});
