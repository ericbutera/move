import { FontAwesomeIcon } from "@fortawesome/react-fontawesome";
import { faArrowsRotate } from "@fortawesome/free-solid-svg-icons";

type Props = { onClear: () => void; onRefresh: () => void; pending: boolean };

export default function ListFilterActions(props: Props) {
  return (
    <div className="flex shrink-0 items-center justify-end gap-2">
      <div className="join">
        <button type="submit" className="join-item btn btn-sm btn-neutral">
          Search
        </button>
        <button
          type="button"
          className="join-item btn btn-sm btn-ghost border-base-300"
          onClick={props.onClear}
        >
          Clear
        </button>
      </div>
      <button
        type="button"
        className="btn btn-sm btn-ghost btn-square"
        aria-label="Refresh list"
        title="Refresh"
        disabled={props.pending}
        onClick={props.onRefresh}
      >
        <FontAwesomeIcon
          icon={faArrowsRotate}
          className="h-4 w-4"
          aria-hidden="true"
        />
      </button>
    </div>
  );
}
