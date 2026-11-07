import type { AdminReceipt } from "@/lib/adminTypes";
import { formatDateTime } from "@/lib/dateFormatting";
import AdminDetails from "./AdminDetails";

type Props = { receipt: AdminReceipt; onClose: () => void };

export default function AdminReceiptDetails({ receipt, onClose }: Props) {
  return (
    <AdminDetails
      title="Strava delivery"
      onClose={onClose}
      fields={[
        ["Receipt ID", receipt.id],
        ["User ID", receipt.user_id],
        ["Delivery ID", receipt.delivery_id],
        ["Event ID", receipt.event_id],
        ["App", receipt.app_id],
        ["Workflow", receipt.workflow_id],
        ["Payload SHA-256", receipt.payload_sha256],
        [
          "Status",
          receipt.accepted ? "Accepted for processing" : "Pending acceptance",
        ],
        ["Received", formatDateTime(receipt.created_at)],
      ]}
    />
  );
}
