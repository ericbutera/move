import { expect, test, vi } from "vitest";
import {
  activitySportSelectionSummary,
  selectActivitySport,
} from "./activitySportSelection";

test("single selection replaces the activity type and supports all types", () => {
  const onChange = vi.fn();
  const selection = { value: "mountain_bike", onChange };
  selectActivitySport(selection, "run");
  expect(onChange).toHaveBeenLastCalledWith("run");
  selectActivitySport(selection, "");
  expect(onChange).toHaveBeenLastCalledWith("");
});

test("multiple selection adds, removes and clears without changing its input", () => {
  const onChange = vi.fn();
  const value = ["mountain_bike", "run"];
  const selection = { multiple: true as const, value, onChange };
  selectActivitySport(selection, "hike");
  expect(onChange).toHaveBeenLastCalledWith(["mountain_bike", "run", "hike"]);
  selectActivitySport(selection, "run");
  expect(onChange).toHaveBeenLastCalledWith(["mountain_bike"]);
  selectActivitySport(selection, "");
  expect(onChange).toHaveBeenLastCalledWith([]);
  expect(value).toEqual(["mountain_bike", "run"]);
});

test.each([{ value: undefined }, { value: "" }, { value: [] }])(
  "empty selection $value summarizes all activity types",
  ({ value }) => {
    expect(activitySportSelectionSummary(value)).toEqual({
      sport: undefined,
      label: "All activity types",
    });
  },
);

test.each([{ value: "mountain_bike" }, { value: ["mountain_bike"] }])(
  "one selected type $value keeps its icon and label",
  ({ value }) => {
    expect(activitySportSelectionSummary(value)).toEqual({
      sport: "mountain_bike",
      label: "Mountain bike",
    });
  },
);

test("several selected types summarize the count", () => {
  expect(activitySportSelectionSummary(["mountain_bike", "run"])).toEqual({
    sport: undefined,
    label: "2 activity types",
  });
});
