import Link from "next/link";
import type { AdminUser } from "@/lib/adminTypes";
import ActionMenu from "../ui/ActionMenu";

type Props = { user: AdminUser; onSelect: (view: "details" | "edit") => void };

export default function AdminUserMenu({ user, onSelect }: Props) {
  return (
    <ActionMenu label={`Open actions for ${user.email}`}>
      <li>
        <button type="button" onClick={() => onSelect("details")}>
          View details
        </button>
      </li>
      <li>
        <button type="button" onClick={() => onSelect("edit")}>
          Edit user
        </button>
      </li>
      <li>
        <Link href={`/admin/users/${user.id}/reprocess`}>
          Reprocess activities
        </Link>
      </li>
      <li>
        <Link href={`/admin/activities?user_id=${user.id}`}>
          View activities
        </Link>
      </li>
      <li>
        <Link href={`/admin/integrations?user_id=${user.id}`}>
          View integration events
        </Link>
      </li>
    </ActionMenu>
  );
}
