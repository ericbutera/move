"use client";

import { useState } from "react";
import { useWorkflowHistory } from "@/lib/useWorkflowRuns";
import type { WorkflowReference } from "@/lib/workflowRuns";
import GenericDataGrid from "../../ui/GenericDataGrid";
import CursorPageControl from "../../ui/CursorPageControl";
import { eventColumns } from "./workflowEventColumns";

type Props = {
  run: WorkflowReference;
  onSelect: (run: WorkflowReference) => void;
};

export default function WorkflowRunHistory({ run, onSelect }: Props) {
  const [open, setOpen] = useState(false);
  const { query, navigation } = useWorkflowHistory(run, open);
  return (
    <details
      className="mt-4"
      onToggle={(event) => setOpen(event.currentTarget.open)}
    >
      <summary className="cursor-pointer text-sm font-semibold">
        Execution history and child runs
      </summary>
      <GenericDataGrid
        label="Execution history"
        rows={query.data?.events ?? []}
        rowKey={(event) => String(event.id)}
        columns={eventColumns(onSelect)}
        pending={query.isPending}
        error={query.error}
        emptyMessage="No retained execution events."
      />
      <CursorPageControl
        navigation={navigation}
        nextCursor={query.data?.next_cursor}
        pending={query.isFetching}
      />
    </details>
  );
}
