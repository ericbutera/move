import Link from "next/link";
import type { Column } from "../../ui/dataGridColumns";
import { formatDateTime } from "@/lib/dateFormatting";
import {
  workflowDuration,
  type WorkflowRun,
  type WorkflowReference,
} from "@/lib/workflowRuns";
import WorkflowStatusBadge from "./WorkflowStatusBadge";
import WorkflowRunActions from "./WorkflowRunActions";

const fields: Column<WorkflowRun>[] = [
  {
    key: "type",
    header: "Workflow",
    render: (row) => (
      <div>
        <div>{row.type}</div>
        <div
          className="max-w-64 truncate text-xs opacity-60"
          title={row.workflow_id}
        >
          {row.workflow_id}
        </div>
      </div>
    ),
  },
  {
    key: "user",
    header: "User",
    render: (row) =>
      row.user_id ? (
        <Link
          href={`/admin/users?q=${row.user_id}`}
          className="link link-hover"
          title={row.user_id}
        >
          {row.user_name || row.user_id.slice(0, 8)}
        </Link>
      ) : (
        "—"
      ),
  },
  {
    key: "provider",
    header: "Provider",
    render: (row) => row.provider || "—",
  },
  {
    key: "status",
    header: "Status",
    render: (row) => <WorkflowStatusBadge status={row.status} />,
  },
  {
    key: "duration",
    header: "Duration",
    render: (row) => workflowDuration(row.duration_seconds),
  },
  {
    key: "started",
    header: "Started (UTC)",
    className: "whitespace-nowrap",
    render: (row) => formatDateTime(row.started_at),
  },
  {
    key: "closed",
    header: "Finished (UTC)",
    className: "whitespace-nowrap",
    render: (row) => (row.closed_at ? formatDateTime(row.closed_at) : "—"),
  },
];
export function workflowColumns(
  onOpen: (run: WorkflowReference) => void,
): Column<WorkflowRun>[] {
  return [
    ...fields,
    {
      key: "actions",
      header: "Actions",
      className: "w-12 whitespace-nowrap text-right",
      render: (row) => <WorkflowRunActions run={row} onOpen={onOpen} />,
    },
  ];
}
