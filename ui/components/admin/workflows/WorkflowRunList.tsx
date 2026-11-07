"use client";

import { useState } from "react";
import type { ListFilters } from "@/lib/useListFilters";
import type { WorkflowReference } from "@/lib/workflowRuns";
import WorkflowRunTable from "./WorkflowRunTable";
import WorkflowRunDialog from "./WorkflowRunDialog";

type Props = { filters: ListFilters; initialRun?: WorkflowReference };

export default function WorkflowRunList({ filters, initialRun }: Props) {
  const [selected, setSelected] = useState(initialRun);
  return (
    <>
      <WorkflowRunTable filters={filters} onOpen={setSelected} />
      {selected && (
        <WorkflowRunDialog
          key={selected.run_id}
          run={selected}
          onSelect={setSelected}
          onClose={() => setSelected(undefined)}
        />
      )}
    </>
  );
}
