import { expect, test } from "vitest";
import { comparisonPlaybackRate } from "./playbackPace";
import { isPublicPage, isRacePage } from "./routeAccess";
test("keeps short attempts real time and scales long comparisons by Bike pace", () => {
  expect(comparisonPlaybackRate(20, "auto")).toBe(1);
  expect(comparisonPlaybackRate(600, "auto")).toBe(24);
  expect(comparisonPlaybackRate(600, "slow")).toBe(16);
  expect(comparisonPlaybackRate(3600, "fast")).toBeCloseTo(3600 / 29.25);
});
test("fullscreen race layout stays separate from public route access", () => {
  expect(isRacePage("/segments/example/race")).toBe(true);
  expect(isPublicPage("/segments/example/race")).toBe(false);
  expect(isRacePage("/segments/example")).toBe(false);
  expect(isRacePage(null)).toBe(false);
});
