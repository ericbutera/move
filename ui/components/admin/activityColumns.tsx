import Link from "next/link";
import type { AdminActivity } from "@/lib/adminTypes";
import type { Column } from "../ui/dataGridColumns";
import { formatDateTime } from "@/lib/dateFormatting";
import AdminActivityActions from "./AdminActivityActions";

export const activityColumns: Column<AdminActivity>[] = [
  {
    key: "id",
    header: "ID",
    render: (row) => <span title={row.id}>{row.id.slice(0, 8)}</span>,
  },
  {
    key: "title",
    header: "Activity",
    className: "max-w-xs truncate",
    render: (row) => <span title={row.title}>{row.title}</span>,
  },
  {
    key: "user",
    header: "User",
    render: (row) => (
      <Link
        href={`/admin/users?q=${row.user_id}`}
        title={row.user_id}
        className="link link-hover"
      >
        {row.user_name || row.user_id}
      </Link>
    ),
  },
  {
    key: "sport",
    header: "Sport",
    render: (row) => row.sport.replaceAll("_", " "),
  },
  { key: "source", header: "Source", render: (row) => row.source },
  {
    key: "format",
    header: "Format",
    render: (row) => row.format.toUpperCase(),
  },
  {
    key: "started",
    header: "Started",
    className: "whitespace-nowrap",
    render: (row) => formatDateTime(row.started_at),
  },
  {
    key: "created",
    header: "Created",
    className: "whitespace-nowrap",
    render: (row) => formatDateTime(row.created_at),
  },
  {
    key: "actions",
    header: "Actions",
    className: "w-12 whitespace-nowrap",
    render: (row) => <AdminActivityActions activity={row} />,
  },
];
