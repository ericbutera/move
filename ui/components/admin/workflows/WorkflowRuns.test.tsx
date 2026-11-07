import { expect, test } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import WorkflowStatusBadge from "./WorkflowStatusBadge";
import WorkflowRunActions from "./WorkflowRunActions";
import WorkflowRunFields from "./WorkflowRunFields";
import { workflowColumns } from "./workflowColumns";
import type { WorkflowDetails } from "@/lib/workflowRuns";

const run: WorkflowDetails = {
  workflow_id: "strava/backfill/<script>",
  run_id: "run",
  namespace: "move",
  type: "strava.backfill",
  category: "strava",
  status: "failed",
  started_at: "2026-11-07T10:00:00Z",
  duration_seconds: 90,
  history_length: 20,
  pending_children: [],
  temporal_url: "https://temporal.example.test/run",
};

test("workflow dates precede rightmost actions and statuses keep distinct tones", () => {
  expect(
    workflowColumns(() => undefined)
      .slice(-3)
      .map((column) => column.key),
  ).toEqual(["started", "closed", "actions"]);
  expect(
    renderToStaticMarkup(<WorkflowStatusBadge status="failed" />),
  ).toContain("badge-error");
  expect(
    renderToStaticMarkup(<WorkflowStatusBadge status="running" />),
  ).toContain("badge-info");
  expect(
    renderToStaticMarkup(<WorkflowStatusBadge status="completed" />),
  ).toContain("badge-success");
});

test("run details preserve exact identity and safely render unknown historical owners", () => {
  const html = renderToStaticMarkup(<WorkflowRunFields run={run} />);
  expect(html).toContain("Run ID");
  expect(html).toContain("Unavailable for this run");
  expect(html).toContain("strava/backfill/&lt;script&gt;");
  expect(html).toContain("1m 30s");
});

test("run actions expose details and optional external history", () => {
  const html = renderToStaticMarkup(
    <WorkflowRunActions run={run} onOpen={() => undefined} />,
  );
  expect(html).toContain("View details");
  expect(html).toContain('rel="noreferrer"');
  expect(html).toContain("Open Temporal");
  expect(html).not.toContain("Terminate");
  expect(
    renderToStaticMarkup(
      <WorkflowRunActions
        run={{ ...run, temporal_url: undefined }}
        onOpen={() => undefined}
      />,
    ),
  ).not.toContain("Open Temporal");
});
