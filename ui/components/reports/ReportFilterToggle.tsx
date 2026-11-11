import { FontAwesomeIcon } from "@fortawesome/react-fontawesome";
import { faFilter } from "@fortawesome/free-solid-svg-icons";
type Props = { expanded: boolean; id: string; toggle: () => void };
export default function ReportFilterToggle({ expanded, id, toggle }: Props) {
  return (
    <button
      type="button"
      className={`btn btn-square btn-sm self-end justify-self-end ${expanded ? "btn-active" : "btn-ghost"}`}
      aria-label="Advanced filters"
      title="Advanced filters"
      aria-expanded={expanded}
      aria-controls={id}
      onClick={toggle}
    >
      <FontAwesomeIcon icon={faFilter} className="size-4" aria-hidden="true" />
    </button>
  );
}
