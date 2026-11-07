import type { WorkflowRun, WorkflowReference } from "@/lib/workflowRuns";
import ActionMenu from "../../ui/ActionMenu";

type Props = { run: WorkflowRun; onOpen: (run: WorkflowReference) => void };

export default function WorkflowRunActions({ run, onOpen }: Props) {
  return (
    <ActionMenu label={`Open actions for ${run.workflow_id}`}>
      <li>
        <button type="button" onClick={() => onOpen(run)}>
          View details
        </button>
      </li>
      {run.temporal_url && (
        <li>
          <a href={run.temporal_url} target="_blank" rel="noreferrer">
            Open Temporal
          </a>
        </li>
      )}
    </ActionMenu>
  );
}
