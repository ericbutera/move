import { expect, test } from "vitest";
import { activityAnalysisKeys } from "./activityQueryKeys";
import { apiClient } from "./apiClient";
test("saved group and run pages share the activity's invalidation scope", () => {
  const keys = activityAnalysisKeys(apiClient("/api"), "ride");
  expect(keys.map((key) => key[1])).toEqual([
    "/activities/{id}/analysis",
    "/activities/{id}/map",
    "/activities/{id}/segments",
    "/activities/{id}/segments/{segment_id}/efforts",
  ]);
  expect(keys).toContainEqual([
    "get",
    "/activities/{id}/segments/{segment_id}/efforts",
    { params: { path: { id: "ride" } } },
  ]);
});
