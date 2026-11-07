import { expect, test } from "vitest";
import { workflowQuery, workflowDuration, workflowHref } from "./workflowRuns";

test("workflow filters use exact IDs, UTC dates and explicit child scope", () => {
  const query = workflowQuery({
    workflow_id: "upload.bulk.test",
    category: "bulk",
    status: "failed",
    user_id: "owner",
    provider: "garmin",
    started_after: "2026-11-01T10:00Z",
    started_before: "",
    include_children: "true",
  });
  expect(query.workflow_id).toBe("upload.bulk.test");
  expect(query.started_after).toBe("2026-11-01T10:00:00.000Z");
  expect(query.started_before).toBeUndefined();
  expect(query.include_children).toBe(true);
  expect(workflowQuery({}).include_children).toBe(false);
});

test("workflow links preserve IDs and duration is readable", () => {
  expect(
    workflowHref({ workflow_id: "strava/backfill/a", run_id: "run" }),
  ).toContain("workflow_id=strava%2Fbackfill%2Fa");
  expect(workflowDuration(4)).toBe("4s");
  expect(workflowDuration(125)).toBe("2m 5s");
  expect(workflowDuration(3700)).toBe("1h 1m");
});
