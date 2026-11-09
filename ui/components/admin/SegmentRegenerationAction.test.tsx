import { expect, test } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { createApiError } from "@/lib/apiErrors";
import SegmentRegenerationAction from "./SegmentRegenerationAction";
import SegmentRegenerationStatus from "./SegmentRegenerationStatus";

test("regeneration is enabled for a selection and disabled while queuing or empty", () => {
  const render = (count: number, disabled: boolean) =>
    renderToStaticMarkup(
      <SegmentRegenerationAction
        count={count}
        disabled={disabled}
        onRegenerate={() => undefined}
      />,
    );
  expect(render(45, false)).toContain("Regenerate efforts (45)");
  expect(render(45, false)).not.toContain('disabled=""');
  expect(render(0, false)).toContain('disabled=""');
  expect(render(45, true)).toContain('disabled=""');
});

test("queue acknowledgment links to its exact task and preserves API errors", () => {
  const html = renderToStaticMarkup(
    <SegmentRegenerationStatus
      data={{
        segment_count: 45,
        task: { workflow_id: "segments-regenerate:owner", run_id: "run" },
      }}
      error={null}
    />,
  );
  expect(html).toContain("Queued effort regeneration for 45 segments");
  expect(html).toContain("workflow_id=segments-regenerate%3Aowner");
  expect(html).toContain("run_id=run");
  expect(html).toContain("View task");
  const error = renderToStaticMarkup(
    <SegmentRegenerationStatus
      error={createApiError(new Response(null, { status: 409 }), {
        detail: "Already running",
      })}
    />,
  );
  expect(error).toContain("Already running");
});
