import type { WorkflowReference } from "@/lib/workflowRuns";

type Props = {
  title: string;
  runs: WorkflowReference[];
  onSelect: (run: WorkflowReference) => void;
};

export default function WorkflowRunLinks({ title, runs, onSelect }: Props) {
  if (!runs.length) return null;
  return (
    <div className="mt-4 text-sm">
      <h3 className="font-semibold">{title}</h3>
      <ul className="space-y-2">
        {runs.map((run) => (
          <li key={run.run_id}>
            <button
              type="button"
              className="link link-hover break-all text-left"
              onClick={() => onSelect(run)}
            >
              {run.workflow_id}
            </button>
          </li>
        ))}
      </ul>
    </div>
  );
}
