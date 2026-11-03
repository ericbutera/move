import type { CSSProperties } from "react";
import { FontAwesomeIcon } from "@fortawesome/react-fontawesome";
import { faChevronDown, faLayerGroup } from "@fortawesome/free-solid-svg-icons";
import { sportLabel } from "@/lib/activitySummary";
import ActivitySportIcon from "./ActivitySportIcon";

export default function ActivitySportTrigger({
  id,
  anchor,
  value,
}: {
  id: string;
  anchor: string;
  value?: string;
}) {
  const label = value ? sportLabel(value) : "All activity types";
  return (
    <button
      type="button"
      popoverTarget={id}
      style={{ anchorName: anchor } as CSSProperties}
      aria-label={`Activity type: ${label}`}
      aria-haspopup="menu"
      className="btn btn-sm gap-2 border-base-300 bg-base-100 font-normal"
    >
      {value ? (
        <ActivitySportIcon sport={value} />
      ) : (
        <FontAwesomeIcon icon={faLayerGroup} aria-hidden="true" />
      )}
      {label}
      <FontAwesomeIcon icon={faChevronDown} aria-hidden="true" />
    </button>
  );
}
