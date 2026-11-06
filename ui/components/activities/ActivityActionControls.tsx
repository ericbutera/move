import ActivitySportFilter from "./ActivitySportFilter";
import ActivityPurposeSelect from "./ActivityPurposeSelect";
import ActivityActionMenu from "./ActivityActionMenu";
import type { useActivityActions } from "@/lib/useActivityActions";
import type { ActivityDetails } from "@/lib/activityEdit";

type Props = {
  activity: ActivityDetails;
  actions: ReturnType<typeof useActivityActions>;
};

export default function ActivityActionControls({ activity, actions }: Props) {
  const pending = actions.mutations.update.isPending;
  return (
    <div className="flex flex-wrap items-center justify-end gap-2">
      <ActivitySportFilter
        value={activity.sport}
        onChange={actions.changeSport}
        allowAll={false}
        iconOnly
        disabled={pending}
      />
      <ActivityPurposeSelect
        value={activity.activity_type}
        disabled={pending}
        onChange={(activity_type) => actions.change({ activity_type })}
      />
      <ActivityActionMenu
        id={activity.id}
        processing={actions.processing}
        deleting={actions.mutations.remove.isPending}
        onEdit={() => actions.setEditing(true)}
        onDelete={actions.remove}
      />
    </div>
  );
}
