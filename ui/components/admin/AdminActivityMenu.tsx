import Link from "next/link";
import ActionMenu from "../ui/ActionMenu";
import {
  adminActivityActions,
  type ActivityAction,
} from "@/lib/useAdminActivityActions";
import type { AdminActivity } from "@/lib/adminTypes";

type Props = {
  activity: AdminActivity;
  onDetails: () => void;
  onAction: (action: ActivityAction) => void;
};

export default function AdminActivityMenu(props: Props) {
  return (
    <ActionMenu label={`Open actions for ${props.activity.title}`}>
      <li>
        <button type="button" onClick={props.onDetails}>
          View details
        </button>
      </li>
      <li>
        <Link href={`/admin/users?q=${props.activity.user_id}`}>
          View owner
        </Link>
      </li>
      {(
        Object.entries(adminActivityActions) as Array<
          [ActivityAction, { title: string }]
        >
      ).map(([action, value]) => (
        <li key={action}>
          <button
            type="button"
            className={action === "delete" ? "text-error" : ""}
            onClick={() => props.onAction(action)}
          >
            {value.title}
          </button>
        </li>
      ))}
    </ActionMenu>
  );
}
