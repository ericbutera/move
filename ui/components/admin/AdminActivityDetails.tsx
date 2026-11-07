import type { AdminActivity } from "@/lib/adminTypes";
import { formatDateTime } from "@/lib/dateFormatting";
import AdminDetails from "./AdminDetails";

type Props = { activity: AdminActivity; onClose: () => void };

export default function AdminActivityDetails({ activity, onClose }: Props) {
  return (
    <AdminDetails
      title={activity.title}
      onClose={onClose}
      fields={[
        ["Activity ID", activity.id],
        ["Owner ID", activity.user_id],
        ["Sport", activity.sport],
        ["Source", activity.source],
        ["Source ID", activity.source_id || "—"],
        ["Format", activity.format.toUpperCase()],
        ["Recording ID", activity.recording_id],
        ["Started", formatDateTime(activity.started_at)],
        ["Created", formatDateTime(activity.created_at)],
      ]}
    />
  );
}
