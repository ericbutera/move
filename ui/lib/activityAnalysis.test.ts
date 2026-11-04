import { expect, test } from "vitest";
import {
  analysisRefetchInterval,
  routeDetailTabs,
  type ActivityAnalysis,
} from "./activityAnalysis";
import { emptyActivityAnalysis } from "@/tests/fixtures/activityAnalysis";

test.each([
  "signals",
  "segments",
  "effort_views",
  "laps",
  "climbs",
  "heart_rate_zones",
] as const)("polls pending %s even when other outputs completed", (output) => {
  const data = {
    ...emptyActivityAnalysis,
    status: { ...emptyActivityAnalysis.status, [output]: "pending" as const },
  };
  expect(analysisRefetchInterval(data)).toBe(1500);
});

test.each(["ready", "empty", "failed", "unavailable"] as const)(
  "stops polling when all outputs are terminal including %s",
  (state) => {
    expect(
      analysisRefetchInterval({
        ...emptyActivityAnalysis,
        status: { ...emptyActivityAnalysis.status, signals: state },
      }),
    ).toBe(false);
  },
);

test("a failed output does not stop another pending output", () => {
  const data: ActivityAnalysis = {
    ...emptyActivityAnalysis,
    status: {
      ...emptyActivityAnalysis.status,
      signals: "failed",
      effort_views: "pending",
    },
  };
  expect(analysisRefetchInterval(data)).toBe(1500);
  expect(analysisRefetchInterval(undefined)).toBe(false);
});

test("unavailable outputs do not claim zero results in tabs", () => {
  expect(routeDetailTabs(emptyActivityAnalysis)).toEqual([
    { key: "segments", label: "Segments", count: 0 },
    { key: "climbs", label: "Climbs", count: undefined },
  ]);
});
