import { expect, test } from "vitest";
import { activityTiles } from "./activityPresentation";
import {
  formatDistance,
  formatDuration,
  formatHeartRate,
} from "./activityFormatting";
import { routePreviewPath } from "./routePreview";
import type { ActivitySummary } from "./activitySummary";

const metrics: ActivitySummary["metrics"] = {
  distance_m: 1609.344,
  elapsed_seconds: 60,
  timer_seconds: null,
  moving_seconds: null,
  ascent_m: 100,
  descent_m: null,
  provenance: {},
  average_heart_rate_bpm: 130,
};

test("cards format saved SI metrics and retain missing-versus-zero values", () => {
  expect(activityTiles(metrics).map((tile) => tile.value)).toEqual([
    "1.0 mi",
    "--",
    "328 ft",
    "1m 00s",
    "130 bpm",
  ]);
  expect(formatDistance(0)).toBe("0.0 mi");
  expect(formatDuration(0)).toBe("0s");
  expect(formatHeartRate(null)).toBe("--");
});

test("route preview preserves source breaks and fits both parts to one extent", () => {
  const path = routePreviewPath({
    parts: [
      {
        points: [
          { latitude: 35, longitude: -82 },
          { latitude: 35.01, longitude: -82 },
        ],
      },
      {
        points: [
          { latitude: 35.02, longitude: -82 },
          { latitude: 35.03, longitude: -82 },
        ],
      },
    ],
  });
  expect(path.match(/M /g)).toHaveLength(2);
  expect(path.match(/L /g)).toHaveLength(2);
  expect(path).not.toMatch(/NaN|Infinity/);
  expect(routePreviewPath({ parts: [] })).toBe("");
});

test("moving time uses its own measurement, including zero", () => {
  expect(activityTiles({ ...metrics, moving_seconds: 0 })[3].value).toBe("0s");
  expect(activityTiles({ ...metrics, moving_seconds: 30 })[3].value).toBe(
    "30s",
  );
});
