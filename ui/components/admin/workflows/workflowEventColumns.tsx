import type { components } from "@/lib/openapi";
import type { WorkflowReference } from "@/lib/workflowRuns";
import type { Column } from "../../ui/dataGridColumns";
import { formatDateTime } from "@/lib/dateFormatting";

type Event = components["schemas"]["WorkflowEvent"];

export function eventColumns(
  onSelect: (run: WorkflowReference) => void,
): Column<Event>[] {
  return [
    { key: "id", header: "ID", render: (event) => event.id },
    {
      key: "type",
      header: "Event",
      render: (event) => event.type.replaceAll(/([a-z])([A-Z])/g, "$1 $2"),
    },
    {
      key: "time",
      header: "Time (UTC)",
      render: (event) => formatDateTime(event.time),
    },
    {
      key: "actions",
      header: "Actions",
      render: (event) =>
        event.child && (
          <button
            type="button"
            className="btn btn-ghost btn-xs"
            onClick={() => onSelect(event.child!)}
          >
            Child run
          </button>
        ),
    },
  ];
}
