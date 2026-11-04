import type { ReactNode } from "react";
import type { ActivityAnalysis } from "@/lib/activityAnalysis";
import ActivityOutputStatus from "./ActivityOutputStatus";
import ActivityClimbsTable from "./ActivityClimbsTable";

export default function ActivityClimbResults({
  data,
  pagination,
}: {
  data: ActivityAnalysis;
  pagination?: ReactNode;
}) {
  return (
    <ActivityOutputStatus
      status={data.status.climbs}
      label="Climb analysis"
      error={data.climbs_error}
    >
      <p className="text-sm text-base-content/70">
        Climbs use recorded heights: at least 20 m net gain, 300 m and 90
        seconds.
      </p>
      <ActivityClimbsTable climbs={data.climbs} />
      {pagination}
    </ActivityOutputStatus>
  );
}
