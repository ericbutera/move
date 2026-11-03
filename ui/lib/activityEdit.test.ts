import { expect, test } from "vitest";
import { activityDraft, activityPatch } from "./activityEdit";
import { activityDetailsFixture } from "@/tests/fixtures/activity";

test("the Bike editor sends changed fields and preserves explicit metadata clears", () => {
  const initial = activityDraft({
    ...activityDetailsFixture,
    description: "Old description",
    private_notes: "Secret",
  });
  expect(activityPatch(initial, initial)).toEqual({});
  const patch = activityPatch(initial, {
    ...initial,
    title: "Evening ride",
    activity_type: "race",
    description: "",
    private_notes: "",
  });
  expect(patch).toEqual({
    title: "Evening ride",
    activity_type: "race",
    description: "",
    private_notes: "",
  });
  expect(patch).not.toHaveProperty("sport");
});
