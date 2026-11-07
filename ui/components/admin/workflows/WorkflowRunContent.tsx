import type { WorkflowDetails, WorkflowReference } from "@/lib/workflowRuns";
import WorkflowRunProgress from "./WorkflowRunProgress";
import WorkflowStatusBadge from "./WorkflowStatusBadge";
import WorkflowRunFields from "./WorkflowRunFields";
import WorkflowRunLinks from "./WorkflowRunLinks";
import WorkflowRunHistory from "./WorkflowRunHistory";

type Props = {
  run: WorkflowDetails;
  onSelect: (run: WorkflowReference) => void;
};

export default function WorkflowRunContent({ run, onSelect }: Props) {
  return (
    <div className="mt-4 max-h-[65vh] overflow-y-auto pr-2">
      <div className="flex items-center justify-between gap-2">
        <WorkflowStatusBadge status={run.status} />
        {run.temporal_url && (
          <a
            href={run.temporal_url}
            target="_blank"
            rel="noreferrer"
            className="link text-sm"
          >
            Open Temporal
          </a>
        )}
      </div>
      <WorkflowRunFields run={run} />
      <WorkflowRunProgress progress={run.progress} />
      <WorkflowRunLinks
        title="Parent run"
        runs={run.parent ? [run.parent] : []}
        onSelect={onSelect}
      />
      <WorkflowRunLinks
        title="Active child runs"
        runs={run.pending_children}
        onSelect={onSelect}
      />
      <WorkflowRunHistory run={run} onSelect={onSelect} />
    </div>
  );
}
