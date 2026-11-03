import { useId } from "react";
import {
  ACTIVITY_SPORT_OPTIONS,
  parseActivitySport,
} from "@/lib/activitySports";
import { sportLabel } from "@/lib/activitySummary";
import type { ActivityDraft, ChangeActivityDraft } from "@/lib/activityEdit";

type Props = {
  draft: ActivityDraft;
  disabled: boolean;
  onChange: ChangeActivityDraft;
};

export default function ActivitySportField(props: Props) {
  const id = useId();
  return (
    <label className="fieldset w-full" htmlFor={id}>
      <span className="label">Activity type</span>
      <select
        id={id}
        className="select w-full"
        value={props.draft.sport}
        disabled={props.disabled}
        onChange={(event) =>
          props.onChange(
            "sport",
            parseActivitySport(event.target.value) ?? "unknown",
          )
        }
      >
        {ACTIVITY_SPORT_OPTIONS.map((sport) => (
          <option key={sport} value={sport}>
            {sportLabel(sport)}
          </option>
        ))}
      </select>
    </label>
  );
}
