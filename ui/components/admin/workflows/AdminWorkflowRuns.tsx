"use client";

import { useSearchParams } from "next/navigation";
import { useListFilters } from "@/lib/useListFilters";
import { workflowFilters } from "@/lib/workflowRuns";
import WorkflowRunList from "./WorkflowRunList";

export default function AdminWorkflowRuns() {
  const filters = useListFilters(workflowFilters);
  const search = useSearchParams();
  const runID = search.get("run_id");
  const initialRun =
    runID && filters.values.workflow_id
      ? { workflow_id: filters.values.workflow_id, run_id: runID }
      : undefined;
  return (
    <WorkflowRunList
      key={JSON.stringify([filters.values, filters.perPage, runID])}
      filters={filters}
      initialRun={initialRun}
    />
  );
}
