"use client";

import ActivityRebuildActions from "./ActivityRebuildActions";
import ActivityActionControls from "./ActivityActionControls";
import ActivityEditModal from "./ActivityEditModal";
import { useActivityActions } from "@/lib/useActivityActions";
import type { ActivityDetails } from "@/lib/activityEdit";

export default function ActivityHeaderActions({
  activity,
}: {
  activity: ActivityDetails;
}) {
  const actions = useActivityActions(activity);
  return (
    <div className="flex flex-col items-start gap-3 sm:items-end">
      <ActivityActionControls activity={activity} actions={actions} />
      <ActivityRebuildActions id={activity.id} />
      {(actions.mutations.update.isError ||
        actions.mutations.remove.isError) && (
        <p role="alert" className="text-sm text-error">
          Unable to change activity. Please try again.
        </p>
      )}
      {actions.editing && (
        <ActivityEditModal
          activity={activity}
          onClose={() => actions.setEditing(false)}
        />
      )}
    </div>
  );
}
