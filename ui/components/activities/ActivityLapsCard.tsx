import AppCard from "../ui/AppCard";
import CardHeader from "../ui/CardHeader";
import ActivityEmptyState from "./ActivityEmptyState";
import ActivityOutputStatus from "./ActivityOutputStatus";
import ActivityLapsTable from "./ActivityLapsTable";
import {
  analysisCompleted,
  type AnalysisStatus,
  type ActivityLap,
} from "@/lib/activityAnalysis";

type Props = { laps: ActivityLap[]; total?: number; status?: AnalysisStatus };

export default function ActivityLapsCard({
  laps,
  total = laps.length,
  status = "ready",
}: Props) {
  const count = `${total} lap${total === 1 ? "" : "s"}`;
  return (
    <AppCard as="section" aria-label="Lap splits">
      <CardHeader
        className="mb-3"
        title="Lap splits"
        actions={
          analysisCompleted(status) && (
            <span className="text-sm text-base-content/60">{count}</span>
          )
        }
      />
      <ActivityOutputStatus status={status} label="Lap analysis">
        {laps.length > 0 ? (
          <ActivityLapsTable laps={laps} />
        ) : (
          <ActivityEmptyState>
            No lap splits are available for this activity.
          </ActivityEmptyState>
        )}
      </ActivityOutputStatus>
    </AppCard>
  );
}
