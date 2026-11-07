import type { AdminFlag } from "@/lib/adminTypes";
import type { Column } from "../ui/dataGridColumns";
import { formatDateTime } from "@/lib/dateFormatting";
import StatusBadge from "../ui/StatusBadge";
import FlagToggle from "./FlagToggle";

export const flagColumns: Column<AdminFlag>[] = [
  { key: "key", header: "Feature", render: (row) => row.key },
  {
    key: "enabled",
    header: "Status",
    render: (row) => (
      <StatusBadge active={row.enabled} yes="Enabled" no="Disabled" />
    ),
  },
  {
    key: "updated",
    header: "Updated",
    className: "whitespace-nowrap",
    render: (row) => formatDateTime(row.updated_at),
  },
  {
    key: "actions",
    header: "Actions",
    className: "w-12",
    render: (row) => <FlagToggle flag={row} />,
  },
];
