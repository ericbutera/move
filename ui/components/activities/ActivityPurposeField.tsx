import { useId } from "react";
import type { ActivityDraft, ChangeActivityDraft } from "@/lib/activityEdit";

type Props = {
  draft: ActivityDraft;
  disabled: boolean;
  onChange: ChangeActivityDraft;
};

export default function ActivityPurposeField(props: Props) {
  const id = useId();
  return (
    <fieldset className="fieldset">
      <legend className="label">Training / race</legend>
      <div className="flex flex-wrap gap-6">
        {(["training", "race"] as const).map((value) => (
          <label key={value} className="flex cursor-pointer items-center gap-2">
            <input
              type="radio"
              name={id}
              className="radio radio-sm"
              value={value}
              checked={props.draft.activity_type === value}
              disabled={props.disabled}
              onChange={() => props.onChange("activity_type", value)}
            />
            {value === "race" ? "Race" : "Training"}
          </label>
        ))}
      </div>
    </fieldset>
  );
}
