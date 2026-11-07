import type { AdminUser } from "@/lib/adminTypes";
import { formatDateTime } from "@/lib/dateFormatting";
import AdminDetails from "./AdminDetails";

type Props = { user: AdminUser; onClose: () => void };

export default function AdminUserDetails({ user, onClose }: Props) {
  return (
    <AdminDetails
      title={user.name}
      onClose={onClose}
      fields={[
        ["User ID", user.user_id],
        ["Public ID", user.id],
        ["Email", user.email],
        ["Created", formatDateTime(user.created_at)],
        ["Updated", formatDateTime(user.updated_at)],
      ]}
    />
  );
}
