import { renderToStaticMarkup } from "react-dom/server";
import { expect, test } from "vitest";
import {
  climbFixture,
  emptyActivityAnalysis,
} from "@/tests/fixtures/activityAnalysis";
import { routeDetailTabs } from "@/lib/activityAnalysis";
import ActivityClimbResults from "./ActivityClimbResults";

test("climb pagination retains activity-wide numbering, source selection and total count", () => {
  const data = {
    ...emptyActivityAnalysis,
    climb_count: 26,
    status: { ...emptyActivityAnalysis.status, climbs: "ready" as const },
    climbs: [{ ...climbFixture, sequence: 26 }],
  };
  const html = renderToStaticMarkup(
    <ActivityClimbResults data={data} pagination={<span>Page 2</span>} />,
  );
  expect(html).toContain("Climb 26");
  expect(html).toContain("/activities/activity?climb=climb#activity-route-map");
  expect(html).toContain("Page 2");
  expect(routeDetailTabs(data)[1].count).toBe(26);
});

test.each(["pending", "failed", "unavailable"] as const)(
  "%s climbs do not claim a completed empty result",
  (state) => {
    const html = renderToStaticMarkup(
      <ActivityClimbResults
        data={{
          ...emptyActivityAnalysis,
          status: { ...emptyActivityAnalysis.status, climbs: state },
        }}
      />,
    );
    expect(html).not.toContain("No climbs meet");
  },
);

test("completed empty climbs explain the detection rules", () => {
  const html = renderToStaticMarkup(
    <ActivityClimbResults
      data={{
        ...emptyActivityAnalysis,
        status: { ...emptyActivityAnalysis.status, climbs: "empty" },
      }}
    />,
  );
  expect(html).toContain("No climbs meet the size rules");
  expect(html).toContain("20 m net gain, 300 m and 90 seconds");
});
