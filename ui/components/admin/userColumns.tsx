import type { AdminUser } from "@/lib/adminTypes";
import type { Column } from "../ui/dataGridColumns";
import { formatDateTime } from "@/lib/dateFormatting";
import StatusBadge from "../ui/StatusBadge";
import AdminUserActions from "./AdminUserActions";

export const userColumns: Column<AdminUser>[] = [
  { key: "id", header: "ID", render: (row) => row.user_id },
  { key: "email", header: "Email", render: (row) => row.email },
  { key: "name", header: "Name", render: (row) => row.name },
  {
    key: "role",
    header: "Role",
    render: (row) => (row.is_admin ? "Administrator" : "User"),
  },
  {
    key: "status",
    header: "Status",
    render: (row) => (
      <StatusBadge active={!row.disabled} yes="Active" no="Disabled" />
    ),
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
    render: (row) => <AdminUserActions user={row} />,
  },
];
