import ActivityTextField from "./ActivityTextField";
import ActivitySportField from "./ActivitySportField";
import ActivityPurposeField from "./ActivityPurposeField";
import type { ActivityDraft, ChangeActivityDraft } from "@/lib/activityEdit";

type Props = {
  draft: ActivityDraft;
  disabled: boolean;
  onChange: ChangeActivityDraft;
};
const textFields = [
  { field: "location_name", label: "Location", multiline: false },
  { field: "description", label: "Description", multiline: true },
  { field: "gear_name", label: "Gear name", multiline: false },
  { field: "private_notes", label: "Private notes", multiline: true },
] as const;

export default function ActivityEditFields(props: Props) {
  return (
    <>
      <ActivityTextField
        label="Title"
        value={props.draft.title}
        disabled={props.disabled}
        onChange={(value) => props.onChange("title", value)}
      />
      <ActivitySportField {...props} />
      <ActivityPurposeField {...props} />
      {textFields.map(({ field, label, multiline }) => (
        <ActivityTextField
          key={field}
          label={label}
          value={props.draft[field]}
          multiline={multiline}
          disabled={props.disabled}
          onChange={(value) => props.onChange(field, value)}
        />
      ))}
    </>
  );
}
