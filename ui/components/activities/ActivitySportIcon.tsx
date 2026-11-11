import { FontAwesomeIcon } from "@fortawesome/react-fontawesome";
import {
  faBicycle,
  faCircleQuestion,
  faLayerGroup,
  faPersonBiking,
  faPersonHiking,
  faPersonRunning,
  faPersonSwimming,
  faPersonWalking,
} from "@fortawesome/free-solid-svg-icons";
import { sportLabel } from "@/lib/activitySummary";
import OffRoadBikeIcon from "../icons/OffRoadBikeIcon";

const icons = {
  run: faPersonRunning,
  walk: faPersonWalking,
  hike: faPersonHiking,
  swim: faPersonSwimming,
  indoor_trainer_ride: faPersonBiking,
  virtual_ride: faPersonBiking,
} as const;

function sportIcon(sport?: string) {
  if (!sport) return faLayerGroup;
  if (sport in icons) return icons[sport as keyof typeof icons];
  if (sport.includes("ride") || sport === "handcycle" || sport === "velomobile")
    return faBicycle;
  return faCircleQuestion;
}

export default function ActivitySportIcon({ sport }: { sport?: string }) {
  const label = sport ? sportLabel(sport) : "All activity types";
  return (
    <span
      role="img"
      aria-label={label}
      title={label}
      className="inline-flex h-5 w-6 shrink-0 items-center justify-center"
    >
      {sport === "mountain_bike" ? (
        <OffRoadBikeIcon />
      ) : (
        <FontAwesomeIcon
          icon={sportIcon(sport)}
          style={{ height: "100%", width: "100%" }}
          aria-hidden="true"
        />
      )}
    </span>
  );
}
