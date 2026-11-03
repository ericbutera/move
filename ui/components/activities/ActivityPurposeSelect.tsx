import { FontAwesomeIcon } from "@fortawesome/react-fontawesome";
import { faChevronDown } from "@fortawesome/free-solid-svg-icons";
import ActivityPurposeOptions from "./ActivityPurposeOptions";

export type ActivityPurposeProps = {
  value: "training" | "race";
  disabled: boolean;
  onChange: (value: "training" | "race") => void;
};

export default function ActivityPurposeSelect(props: ActivityPurposeProps) {
  const label = props.value === "race" ? "Race" : "Training";
  return (
    <div className="dropdown dropdown-end">
      <button
        type="button"
        tabIndex={0}
        className="badge badge-outline h-8 gap-2 border-base-300 px-3"
        disabled={props.disabled}
        aria-haspopup="menu"
        aria-label={`Change training/race: ${label}`}
      >
        {label}
        <FontAwesomeIcon
          icon={faChevronDown}
          className="h-2.5 w-2.5"
          aria-hidden="true"
        />
      </button>
      <ActivityPurposeOptions {...props} />
    </div>
  );
}
