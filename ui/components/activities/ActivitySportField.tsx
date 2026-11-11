import { parseActivitySport } from "@/lib/activitySports";
import type { ActivityDraft, ChangeActivityDraft } from "@/lib/activityEdit";
import ActivitySportFilter from "./ActivitySportFilter";

type Props = {
  draft: ActivityDraft;
  disabled: boolean;
  onChange: ChangeActivityDraft;
};

export default function ActivitySportField(props: Props) {
  return (
    <fieldset className="fieldset w-full">
      <legend className="label">Activity type</legend>
      <ActivitySportFilter
        value={props.draft.sport}
        disabled={props.disabled}
        allowAll={false}
        className="h-10 w-full"
        onChange={(value) =>
          props.onChange("sport", parseActivitySport(value) ?? "unknown")
        }
      />
    </fieldset>
  );
}
