import type { AdminConnection } from "@/lib/adminTypes";
import type { Column } from "../ui/dataGridColumns";
import { formatDateTime } from "@/lib/dateFormatting";
import StatusBadge from "../ui/StatusBadge";
import AdminDisconnect from "./AdminDisconnect";

export const connectionColumns: Column<AdminConnection>[] = [
  { key: "name", header: "User", render: (row) => row.name },
  { key: "email", header: "Email", render: (row) => row.email },
  { key: "athlete", header: "Strava athlete", render: (row) => row.athlete_id },
  {
    key: "backfill",
    header: "Initial import",
    render: (row) => (
      <StatusBadge
        active={!row.backfill_pending}
        yes="Dispatched"
        no="Pending"
      />
    ),
  },
  {
    key: "connected",
    header: "Connected",
    className: "whitespace-nowrap",
    render: (row) => formatDateTime(row.connected_at),
  },
  {
    key: "actions",
    header: "Actions",
    className: "w-12",
    render: (row) => <AdminDisconnect connection={row} />,
  },
];
