import type { CSSProperties } from "react";
import { FontAwesomeIcon } from "@fortawesome/react-fontawesome";
import { faChevronDown, faLayerGroup } from "@fortawesome/free-solid-svg-icons";
import { sportLabel } from "@/lib/activitySummary";
import ActivitySportIcon from "./ActivitySportIcon";

type Props = {
  id: string;
  anchor: string;
  value?: string;
  iconOnly?: boolean;
  disabled?: boolean;
};

export default function ActivitySportTrigger({
  id,
  anchor,
  value,
  iconOnly = false,
  disabled = false,
}: Props) {
  const label = value ? sportLabel(value) : "All activity types";
  return (
    <button
      type="button"
      disabled={disabled}
      popoverTarget={id}
      style={{ anchorName: anchor } as CSSProperties}
      aria-label={`Activity type: ${label}`}
      aria-haspopup="menu"
      className={
        iconOnly
          ? "btn btn-ghost btn-square btn-sm"
          : "btn btn-sm gap-2 border-base-300 bg-base-100 font-normal"
      }
    >
      {value ? (
        <ActivitySportIcon sport={value} />
      ) : (
        <FontAwesomeIcon icon={faLayerGroup} aria-hidden="true" />
      )}
      {!iconOnly && label}
      {!iconOnly && <FontAwesomeIcon icon={faChevronDown} aria-hidden="true" />}
    </button>
  );
}
