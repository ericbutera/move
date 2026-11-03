import { expect, test } from "vitest";
import { measurementRows } from "./activityPresentation";
import { formatCadence, formatPower } from "./activityFormatting";
import { activityFixture } from "@/tests/fixtures/activity";

test("detail measurements show available sensors and preserve missing readings", () => {
  expect(
    measurementRows(activityFixture.metrics).map((row) => row.label),
  ).toEqual(["Speed", "Heart rate"]);
  expect(formatPower(0)).toBe("0 W");
  expect(formatCadence(null)).toBe("--");
});
