import { FontAwesomeIcon } from "@fortawesome/react-fontawesome";
import { faBars } from "@fortawesome/free-solid-svg-icons";

type Props = { deleting: boolean; onEdit: () => void; onDelete: () => void };

export default function ActivityActionMenu(props: Props) {
  return (
    <div className="dropdown dropdown-end">
      <button
        type="button"
        tabIndex={0}
        className="btn btn-ghost btn-square btn-sm"
        aria-label="Open activity actions"
      >
        <FontAwesomeIcon icon={faBars} className="h-4 w-4" aria-hidden="true" />
      </button>
      <ul
        tabIndex={0}
        className="dropdown-content menu z-20 mt-2 w-56 rounded-box border border-base-300 bg-base-100 p-2 shadow-lg"
      >
        <li>
          <button type="button" onClick={props.onEdit}>
            Edit activity
          </button>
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
      </ul>
    </div>
  );
}
