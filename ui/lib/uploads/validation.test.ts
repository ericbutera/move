import { expect, it } from "vitest";
import { validateActivity } from "./validation";
import { activityFile } from "@/tests/fixtures/activities";

it.each(["ride.fit", "ride.tcx", "ride.gpx"])(
  "accepts a single %s activity",
  (name) => {
    expect(() => validateActivity(activityFile({ name }))).not.toThrow();
  },
);

it.each([0, 49_999_999, 50_000_000])(
  "requires a nonempty activity smaller than 50 MB: %s bytes",
  (size) => {
    const file = activityFile();
    Object.defineProperty(file, "size", { value: size });
    let accepted = true;
    try {
      validateActivity(file);
    } catch {
      accepted = false;
    }
    expect(accepted).toBe(size > 0 && size < 50_000_000);
  },
);

it("rejects ZIP exports as individual activities", () => {
  expect(() =>
    validateActivity(activityFile({ name: "export.zip" })),
  ).toThrow();
});
