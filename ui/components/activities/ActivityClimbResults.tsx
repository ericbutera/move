import type { ActivityAnalysis } from "@/lib/activityAnalysis";
import ActivityOutputStatus from "./ActivityOutputStatus";
import ActivityClimbsTable from "./ActivityClimbsTable";

export default function ActivityClimbResults({
  data,
}: {
  data: ActivityAnalysis;
}) {
  return (
    <ActivityOutputStatus status={data.status.climbs} label="Climb analysis">
      <ActivityClimbsTable climbs={data.climbs} />
    </ActivityOutputStatus>
  );
}
