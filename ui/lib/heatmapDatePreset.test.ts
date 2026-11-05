import { expect, test } from "vitest";
import { heatmapDatePreset } from "./heatmapDatePreset";
const today = new Date("2024-03-01T23:59:00Z");
test("UTC presets include today and handle leap years", () => {
  expect(heatmapDatePreset("month", today)).toEqual({
    from: "2024-02-01T00:00:00.000Z",
    to: "2024-03-02T00:00:00.000Z",
  });
  expect(heatmapDatePreset("year", today)).toEqual({
    from: "2024-01-01T00:00:00.000Z",
    to: "2024-03-02T00:00:00.000Z",
  });
  expect(heatmapDatePreset("all", today)).toEqual({ from: "", to: "" });
});
