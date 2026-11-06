import { expect, test } from "vitest";
import { runRows } from "./activitySegments";
import { activityRunsFixture } from "@/tests/fixtures/activitySegments";
test("run numbers remain absolute across pages and untimed runs stay missing", () => {
  const data = {
    ...activityRunsFixture,
    efforts: [{ ...activityRunsFixture.efforts[0], duration_seconds: null }],
  };
  expect(runRows(data)[0]).toMatchObject({ run: 26, seconds: null });
});
