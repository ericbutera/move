import AppCard from "../ui/AppCard";
import CardHeader from "../ui/CardHeader";
import ActivityEmptyState from "./ActivityEmptyState";
import ActivityLapsTable from "./ActivityLapsTable";
import type { ActivityLap } from "@/lib/activityAnalysis";

export default function ActivityLapsCard({ laps }: { laps: ActivityLap[] }) {
  const count = `${laps.length} lap${laps.length === 1 ? "" : "s"}`;
  return (
    <AppCard as="section" aria-label="Lap splits">
      <CardHeader
        className="mb-3"
        title="Lap splits"
        actions={<span className="text-sm text-base-content/60">{count}</span>}
      />
      {laps.length > 0 ? (
        <ActivityLapsTable laps={laps} />
      ) : (
        <ActivityEmptyState>
          No lap splits are available for this activity.
        </ActivityEmptyState>
      )}
    </AppCard>
  );
}
