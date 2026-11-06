import { expect, test } from "vitest";
import {
  emphasisLabel,
  emphasisOpacity,
  parseHeatmapEmphasis,
} from "./heatmapEmphasis";
test("stored emphasis defaults safely and preserves the slider positions", () => {
  for (const raw of [null, "", "oops", "101", "-101"])
    expect(parseHeatmapEmphasis(raw)).toBe(100);
  expect(parseHeatmapEmphasis("-100")).toBe(-100);
  expect(parseHeatmapEmphasis("0")).toBe(0);
  expect(parseHeatmapEmphasis("50")).toBe(50);
});
test("the legend uses the same rare, equal and frequent intensity blend as tiles", () => {
  expect(emphasisOpacity(100 / 255, 100)).toBeCloseTo(100 / 255, 10);
  expect(emphasisOpacity(1, 100)).toBe(1);
  expect(emphasisOpacity(100 / 255, -100)).toBe(1);
  expect(emphasisOpacity(1, -100)).toBeCloseTo(100 / 255, 10);
  expect(emphasisOpacity(100 / 255, 0)).toBe(1);
  expect(emphasisOpacity(1, 0)).toBe(1);
  expect(emphasisOpacity(100 / 255, 50)).toBeCloseTo(178 / 255, 10);
});
test("slider values have readable direction and strength labels", () => {
  expect(emphasisLabel(-100)).toBe("Less ridden · 100%");
  expect(emphasisLabel(0)).toBe("All equally");
  expect(emphasisLabel(50)).toBe("More ridden · 50%");
});
