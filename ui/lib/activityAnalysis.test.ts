import { expect, test } from "vitest";
import { routeDetailTabs } from "./activityAnalysis";
import { emptyActivityAnalysis } from "@/tests/fixtures/activityAnalysis";
test("unavailable outputs do not claim zero results in tabs", () => {
  expect(routeDetailTabs(emptyActivityAnalysis)).toEqual([
    { key: "segments", label: "Segments" },
    { key: "climbs", label: "Climbs", count: undefined },
  ]);
});
