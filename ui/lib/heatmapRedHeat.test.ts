import { expect, test } from "vitest";
import {
  heatmapDensityStyle,
  heatmapPaletteSwatch,
  heatmapPalette,
} from "./heatmapColors";
import { redHeatColor } from "./heatmapRedHeat";

test("the Red heat swatch previews the actual multi-color ramp", () => {
  const swatch = heatmapPaletteSwatch(heatmapPalette("red-heat"));
  expect(swatch).toContain("linear-gradient");
  expect(swatch).toContain("rgb(120, 0, 24)");
  expect(swatch).toContain("rgb(249, 120, 42)");
  expect(swatch).toContain("rgb(255, 248, 231)");
});

test("emphasis changes gradient colors while single-color palettes retain opacity", () => {
  expect(heatmapDensityStyle("red-heat", 100 / 255, 100)).toEqual({
    background: "rgb(120, 0, 24)",
    opacity: 1,
  });
  expect(heatmapDensityStyle("red-heat", 100 / 255, -100)).toEqual({
    background: "rgb(255, 248, 231)",
    opacity: 1,
  });
  expect(heatmapDensityStyle("red-heat", 100 / 255, 0)).toEqual({
    background: "rgb(255, 248, 231)",
    opacity: 1,
  });
  expect(heatmapDensityStyle("blue", 100 / 255, 100).opacity).toBeCloseTo(
    100 / 255,
  );
  expect(redHeatColor(178 / 255)).toBe("rgb(235, 86, 41)");
});
