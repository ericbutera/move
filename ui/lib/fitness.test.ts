import { describe, expect, it } from "vitest";
import { fitnessBounds, fitnessNumber } from "./fitness";

describe("fitness display", () => {
  it("clamps calendar-month ranges and uses UTC days", () => {
    expect(fitnessBounds(3, new Date("2026-05-31T23:00:00Z"))).toEqual({
      start_date: "2026-02-28",
      end_date: "2026-05-31",
    });
  });
  it("requests all saved history without guessing an earliest activity date", () => {
    expect(fitnessBounds("all", new Date("2026-05-31T23:00:00Z"))).toEqual({
      all_time: true,
      end_date: "2026-05-31",
    });
  });
  it("preserves absent metrics while displaying saved values", () => {
    expect(fitnessNumber()).toBe("--");
    expect(fitnessNumber(12.34)).toBe("12.3");
  });
});
