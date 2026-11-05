import { expect, test } from "vitest";
import { builderFixture } from "@/tests/fixtures/segmentBuilder";
import {
  builderSelection,
  initialBuilderSelection,
  moveBuilderBoundary,
  builderCrop,
  builderDistance,
  builderDuration,
  selectedBuilderPoints,
} from "./segmentBuilder";
test("builder selection maps display positions back to exact saved sample boundaries", () => {
  const source = builderFixture();
  const initial = builderSelection(source.points);
  const selection = moveBuilderBoundary(initial, "start", 1),
    points = selectedBuilderPoints(source.points, selection);
  expect(builderCrop(source, " Hill ", selection)).toEqual({
    recording_id: source.recording_id,
    recording_sha256: source.recording_sha256,
    title: "Hill",
    part_no: 3,
    first_sample: 3,
    last_sample: 6,
  });
  expect(builderDistance(points)).toBe(100);
  expect(builderDuration(points)).toBe(10);
});
test("controls preserve a two-point window and unknown progress remains unknown", () => {
  const source = builderFixture(),
    selection = builderSelection(source.points);
  expect(moveBuilderBoundary(selection, "start", 100).start).toBe(1);
  expect(moveBuilderBoundary(selection, "end", 0).end).toBe(1);
  source.points[2].progress_part = 1;
  expect(builderDistance(source.points)).toBeNull();
  source.points[2].recorded_at = null;
  expect(builderDuration(source.points)).toBeNull();
  expect(() => builderCrop(source, "Hill", { start: 1, end: 1 })).toThrow();
});

test("editing reopens the saved sample window within the original part", () => {
  const source = builderFixture();
  source.edit = {
    id: "segment-id",
    sha256: "b".repeat(64),
    title: "Hill",
    first_sample: 3,
    last_sample: 6,
  };
  expect(initialBuilderSelection(source)).toEqual({ start: 1, end: 2 });
  expect(
    builderCrop(source, "Hill", initialBuilderSelection(source)).first_sample,
  ).toBe(3);
});
