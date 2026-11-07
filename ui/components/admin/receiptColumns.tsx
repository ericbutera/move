import type { AdminReceipt } from "@/lib/adminTypes";
import type { Column } from "../ui/dataGridColumns";
import { formatDateTime } from "@/lib/dateFormatting";
import StatusBadge from "../ui/StatusBadge";
import AdminReceiptActions from "./AdminReceiptActions";

export const receiptColumns: Column<AdminReceipt>[] = [
  { key: "provider", header: "Provider", render: () => "Strava" },
  {
    key: "user",
    header: "User",
    render: (row) => <span title={row.user_id}>{row.user_id.slice(0, 8)}</span>,
  },
  {
    key: "delivery",
    header: "Delivery",
    render: (row) => (
      <span title={row.delivery_id}>{row.delivery_id.slice(0, 8)}</span>
    ),
  },
  {
    key: "workflow",
    header: "Workflow",
    className: "max-w-xs truncate",
    render: (row) => <span title={row.workflow_id}>{row.workflow_id}</span>,
  },
  {
    key: "status",
    header: "Status",
    render: (row) => (
      <StatusBadge
        active={row.accepted}
        yes="Accepted"
        no="Pending acceptance"
      />
    ),
  },
  {
    key: "when",
    header: "When",
    className: "whitespace-nowrap",
    render: (row) => formatDateTime(row.created_at),
  },
  {
    key: "actions",
    header: "Actions",
    className: "w-12",
    render: (row) => <AdminReceiptActions receipt={row} />,
  },
];
