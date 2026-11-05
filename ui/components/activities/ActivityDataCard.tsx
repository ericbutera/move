import ActivityAchievementHighlights from "./ActivityAchievementHighlights";
import AppCard from "../ui/AppCard";
import CardHeader from "../ui/CardHeader";
import ActivityMeasurements from "./ActivityMeasurements";
import ActivityRecordingFacts from "./ActivityRecordingFacts";
import type { ActivityDetails } from "@/lib/activityEdit";

export default function ActivityDataCard({
  activity,
}: {
  activity: ActivityDetails;
}) {
  return (
    <AppCard as="section" aria-label="Activity data" bodyClassName="gap-3">
      <CardHeader title="Activity data" />
      <div className="grid min-w-0 gap-4 md:grid-cols-2 md:gap-6">
        <ActivityMeasurements metrics={activity.metrics} />
        <ActivityRecordingFacts activity={activity} />
      </div>
      {activity.description && (
        <p className="whitespace-pre-wrap text-sm text-base-content/80">
          {activity.description}
        </p>
      )}
      <ActivityAchievementHighlights activity={activity} />
    </AppCard>
  );
}
