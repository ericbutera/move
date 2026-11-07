import { expect, test } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import UserReprocessStatus from "./UserReprocessStatus";
import UserReprocessForm from "./UserReprocessForm";
test("admin form requires a UUID and has an explicit account selection", () => {
  const html = renderToStaticMarkup(
    <UserReprocessForm onSelect={() => undefined} />,
  );
  expect(html).toContain('name="user_id"');
  expect(html).toContain("pattern=");
  expect(html).toContain("Load account");
});
test("missing retained history is not displayed as completed or zero activities", () => {
  const html = renderToStaticMarkup(
    <UserReprocessStatus
      status={{ status: "not_found", workflow_id: "job" }}
    />,
  );
  expect(html).toContain("No retained reprocessing run");
  expect(html).not.toContain("Completed");
});
test("partial results retain counts, publication status and activity failures", () => {
  const html = renderToStaticMarkup(
    <UserReprocessStatus
      status={{
        status: "partial",
        workflow_id: "job",
        summary: {
          scope: {
            user_id: "owner",
            requested_by: "admin",
            before: "2026-11-07T00:00:00Z",
            total: 27,
          },
          result: {
            processed: 26,
            failed: 1,
            skipped: 0,
            phase: "finished",
            errors: [
              { activity_id: "failed-ride", message: "Original retained" },
            ],
          },
        },
      }}
    />,
  );
  expect(html).toContain("completed with failures");
  expect(html).toContain("26");
  expect(html).toContain("failed-ride");
  expect(html).toContain("Original retained");
});
