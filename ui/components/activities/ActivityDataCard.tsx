import AppCard from "../ui/AppCard";
import CardHeader from "../ui/CardHeader";
import ActivityMeasurements from "./ActivityMeasurements";
import ActivityRecordingFacts from "./ActivityRecordingFacts";
import type { ActivitySummary } from "@/lib/activitySummary";

export default function ActivityDataCard({
  activity,
}: {
  activity: ActivitySummary;
}) {
  return (
    <AppCard as="section" aria-label="Activity data" bodyClassName="gap-3">
      <CardHeader title="Activity data" />
      <div className="grid min-w-0 gap-4 md:grid-cols-2 md:gap-6">
        <ActivityMeasurements metrics={activity.metrics} />
        <ActivityRecordingFacts activity={activity} />
      </div>
      {/* Gear, calories, notes and description await their Move metadata producers. */}
    </AppCard>
  );
}
