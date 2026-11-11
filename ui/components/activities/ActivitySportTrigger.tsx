import type { CSSProperties } from "react";
import { FontAwesomeIcon } from "@fortawesome/react-fontawesome";
import { faChevronDown } from "@fortawesome/free-solid-svg-icons";
import { activitySportSelectionSummary } from "@/lib/activitySportSelection";
import ActivitySportIcon from "./ActivitySportIcon";

type Props = {
  id: string;
  anchor: string;
  value?: string | string[];
  iconOnly?: boolean;
  disabled?: boolean;
  className?: string;
};

export default function ActivitySportTrigger(props: Props) {
  const { sport, label } = activitySportSelectionSummary(props.value);
  const style = props.iconOnly
    ? "btn btn-ghost btn-square btn-sm"
    : "btn btn-sm gap-2 border-base-300 bg-base-100 font-normal";
  return (
    <button
      type="button"
      disabled={props.disabled}
      popoverTarget={props.id}
      style={{ anchorName: props.anchor } as CSSProperties}
      aria-label={`Activity type: ${label}`}
      aria-haspopup="menu"
      className={`${style} ${props.className ?? ""}`}
    >
      <ActivitySportIcon sport={sport} />
      {!props.iconOnly && (
        <span className="min-w-0 flex-1 truncate text-left">{label}</span>
      )}
      {!props.iconOnly && (
        <FontAwesomeIcon icon={faChevronDown} aria-hidden="true" />
      )}
    </button>
  );
}
