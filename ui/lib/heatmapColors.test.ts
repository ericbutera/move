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
