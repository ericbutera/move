import Link from "next/link";
import ActionMenu from "../ui/ActionMenu";
import ActivityRebuildActions from "./ActivityRebuildActions";

type Props = {
  id: string;
  deleting: boolean;
  onEdit: () => void;
  onDelete: () => void;
};

export default function ActivityActionMenu(props: Props) {
  return (
    <ActionMenu label="Open activity actions">
      <li>
        <button type="button" onClick={props.onEdit}>
          Edit activity
        </button>
      </li>
      <ActivityRebuildActions id={props.id} />
      <li>
        <Link href={"/segments/builder?activityId=" + props.id}>
          Create segment
        </Link>
      </li>
      <li>
        <button
          type="button"
          className="text-error"
          onClick={props.onDelete}
          disabled={props.deleting}
        >
          {props.deleting ? "Deleting..." : "Delete activity"}
        </button>
      </li>
    </ActionMenu>
  );
}
