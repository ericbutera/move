import type { ListFilters } from "@/lib/useListFilters";
import type { WorkflowReference } from "@/lib/workflowRuns";
import { useWorkflowRuns } from "@/lib/useWorkflowRuns";
import CursorList from "../../ui/CursorList";
import { workflowColumns } from "./workflowColumns";

type Props = { filters: ListFilters; onOpen: (run: WorkflowReference) => void };

export default function WorkflowRunTable({ filters, onOpen }: Props) {
  const { query, navigation, displayed, indexed } = useWorkflowRuns(filters);
  return (
    <>
      <CursorList
        title="Workflow runs"
        description="Import and reprocessing history. Parent runs are shown by default. Recent changes may take a moment to appear. Older runs may no longer be available."
        filters={displayed}
        navigation={navigation}
        query={query}
        nextCursor={query.data?.next_cursor}
        rows={query.data?.executions ?? []}
        rowKey={(row) => row.run_id}
        columns={workflowColumns(onOpen)}
        emptyMessage="No workflow runs found matching criteria."
      />
      {!indexed && (
        <p className="mt-2 text-sm opacity-60">
          User and provider filters are not enabled. Workflow, category, status,
          and date filters are available.
        </p>
      )}
    </>
  );
}
