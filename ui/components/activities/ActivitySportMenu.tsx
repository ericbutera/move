import { ACTIVITY_SPORT_OPTIONS } from "@/lib/activitySports";
import { sportLabel } from "@/lib/activitySummary";
import {
  selectActivitySport,
  type ActivitySportSelection,
} from "@/lib/activitySportSelection";
import ActivitySportIcon from "./ActivitySportIcon";
import ActivitySportOption from "./ActivitySportOption";

type Props = ActivitySportSelection & { allowAll?: boolean };

export default function ActivitySportMenu(props: Props) {
  const selected =
    typeof props.value === "string" ? [props.value] : (props.value ?? []);
  return (
    <>
      {(props.allowAll ?? true) && (
        <ActivitySportOption
          label="All activity types"
          icon={<ActivitySportIcon />}
          selected={!selected.some(Boolean)}
          multiple={props.multiple}
          onSelect={() => selectActivitySport(props, "")}
        />
      )}
      {ACTIVITY_SPORT_OPTIONS.map((sport) => (
        <ActivitySportOption
          key={sport}
          label={sportLabel(sport)}
          icon={<ActivitySportIcon sport={sport} />}
          selected={selected.includes(sport)}
          multiple={props.multiple}
          onSelect={() => selectActivitySport(props, sport)}
        />
      ))}
    </>
  );
}
