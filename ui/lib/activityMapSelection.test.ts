import { expect, test } from "vitest";
import {
  selectedMapIds,
  toggleMapSelection,
  clearMapSelection,
} from "./activityMapSelection";
test("multiple map selections retain unrelated filters and clear single-run links", () => {
  const params = new URLSearchParams("segment=one&efforts=run&tab=climbs");
  const next = toggleMapSelection(params, "segments", "two");
  expect(selectedMapIds(next, "segments")).toEqual(["one", "two"]);
  expect(next.has("efforts")).toBe(false);
  expect(
    selectedMapIds(toggleMapSelection(next, "segments", "one"), "segments"),
  ).toEqual(["two"]);
  expect(clearMapSelection(next).toString()).toBe("tab=climbs");
});
