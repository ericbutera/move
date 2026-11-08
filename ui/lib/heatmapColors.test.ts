import { expect, test } from "vitest";
import { heatmapPalette, heatmapPaletteColor } from "./heatmapColors";
function channels(id: string) {
  return heatmapPaletteColor(heatmapPalette(id)).match(/\d+/g)!.map(Number);
}
test("Charcoal is neutral and dark enough to stand apart from pale terrain", () => {
  const charcoal = channels("charcoal");
  expect(heatmapPalette("charcoal").label).toBe("Charcoal");
  expect(Math.max(...charcoal) - Math.min(...charcoal)).toBeLessThan(1);
  expect(Math.max(...charcoal)).toBeLessThan(100);
  expect(Math.min(...charcoal)).toBeGreaterThan(0);
});
test("Pink remains vivid when switching back from the neutral palette", () => {
  const [red, green, blue] = channels("pink");
  expect(red).toBeGreaterThan(green);
  expect(red).toBeGreaterThan(blue);
  expect(red - green).toBeGreaterThan(200);
});

test("Red heat keeps rare routes dark and the busiest routes near-white", () => {
  expect(heatmapPalette("red-heat").label).toBe("Red heat");
  expect(heatmapPaletteColor(heatmapPalette("red-heat"), 100 / 255)).toBe(
    "rgb(120, 0, 24)",
  );
  expect(heatmapPaletteColor(heatmapPalette("red-heat"), 155 / 255)).toBe(
    "rgb(217, 39, 39)",
  );
  expect(heatmapPaletteColor(heatmapPalette("red-heat"), 195 / 255)).toBe(
    "rgb(249, 120, 42)",
  );
  expect(heatmapPaletteColor(heatmapPalette("red-heat"), 225 / 255)).toBe(
    "rgb(255, 201, 107)",
  );
  expect(heatmapPaletteColor(heatmapPalette("red-heat"))).toBe(
    "rgb(255, 248, 231)",
  );
});
