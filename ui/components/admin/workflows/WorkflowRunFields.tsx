import type { WorkflowDetails } from "@/lib/workflowRuns";
import { workflowDuration } from "@/lib/workflowRuns";
import { formatDateTime } from "@/lib/dateFormatting";

export default function WorkflowRunFields({ run }: { run: WorkflowDetails }) {
  const fields = [
    ["Workflow ID", run.workflow_id],
    ["Run ID", run.run_id],
    ["Namespace", run.namespace],
    ["Workflow", run.type],
    ["User", run.user_name || run.user_id || "Unavailable for this run"],
    ["Provider", run.provider || "—"],
    ["Started (UTC)", formatDateTime(run.started_at)],
    ["Finished (UTC)", run.closed_at ? formatDateTime(run.closed_at) : "—"],
    ["Duration", workflowDuration(run.duration_seconds)],
    ["History events", run.history_length],
  ];
  return (
    <dl className="mt-4 grid grid-cols-1 gap-3 text-sm sm:grid-cols-2">
      {fields.map(([label, value]) => (
        <div key={label}>
          <dt className="font-semibold">{label}</dt>
          <dd className="break-all">{value}</dd>
        </div>
      ))}
    </dl>
  );
}
