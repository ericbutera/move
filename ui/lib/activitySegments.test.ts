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

test("fastest marker uses the saved best effort across run pages", () => {
  expect(runRows(activityRunsFixture, "last-effort")[0].isFastestOfDay).toBe(
    true,
  );
  expect(runRows(activityRunsFixture, "other-effort")[0].isFastestOfDay).toBe(
    false,
  );
  expect(runRows(activityRunsFixture)[0].isFastestOfDay).toBe(false);
});

test("displayed durations cannot override the DAG's saved fastest-effort identity", () => {
  const data = {
    ...activityRunsFixture,
    efforts: [
      {
        ...activityRunsFixture.efforts[0],
        id: "shorter-on-page",
        duration_seconds: 1,
      },
      {
        ...activityRunsFixture.efforts[0],
        id: "saved-best",
        duration_seconds: 30,
      },
    ],
  };
  const rows = runRows(data, "saved-best");
  expect(rows.map((row) => row.isFastestOfDay)).toEqual([false, true]);
  expect(runRows(data).some((row) => row.isFastestOfDay)).toBe(false);
});
