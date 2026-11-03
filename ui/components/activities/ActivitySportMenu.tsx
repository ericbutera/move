import { FontAwesomeIcon } from "@fortawesome/react-fontawesome";
import { faLayerGroup } from "@fortawesome/free-solid-svg-icons";
import { ACTIVITY_SPORT_OPTIONS } from "@/lib/activitySports";
import { sportLabel } from "@/lib/activitySummary";
import ActivitySportIcon from "./ActivitySportIcon";
import ActivitySportOption from "./ActivitySportOption";

export default function ActivitySportMenu({
  value,
  onChange,
  allowAll = true,
}: {
  value?: string;
  allowAll?: boolean;
  onChange: (value: string) => void;
}) {
  return (
    <>
      {allowAll && (
        <ActivitySportOption
          label="All activity types"
          icon={<FontAwesomeIcon icon={faLayerGroup} />}
          selected={!value}
          onSelect={() => onChange("")}
        />
      )}
      {ACTIVITY_SPORT_OPTIONS.map((sport) => (
        <ActivitySportOption
          key={sport}
          label={sportLabel(sport)}
          icon={<ActivitySportIcon sport={sport} />}
          selected={value === sport}
          onSelect={() => onChange(sport)}
        />
      ))}
    </>
  );
}
