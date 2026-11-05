import { expect, test } from "vitest";
import { initialEffortSelection, toggleEffort } from "./effortSelection";
import { effortAttempt } from "@/tests/fixtures/effort";
test("initially selects three timed attempts but respects explicitly clearing them", () => {
  const efforts = ["one", "two", "three", "four"].map((id) =>
    effortAttempt(id),
  );
  expect(initialEffortSelection(null, efforts)).toEqual([
    "one",
    "two",
    "three",
  ]);
  expect(initialEffortSelection("", efforts)).toEqual([]);
});
test("removal preserves remaining selection order and addition stays bounded", () => {
  expect(toggleEffort(["one", "two", "three"], "two")).toEqual([
    "one",
    "three",
  ]);
  const full = Array.from({ length: 8 }, (_, index) => String(index));
  expect(toggleEffort(full, "nine")).toEqual(full);
});
