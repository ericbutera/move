import AppCard from "../ui/AppCard";
import CardHeader from "../ui/CardHeader";
import ActivityEmptyState from "./ActivityEmptyState";
import ActivityZoneRow from "./ActivityZoneRow";
import ActivityOutputStatus from "./ActivityOutputStatus";
import type { AnalysisStatus, HeartRateZone } from "@/lib/activityAnalysis";

export default function ActivityZoneDistribution({
  zones,
  status = "ready",
}: {
  zones: HeartRateZone[];
  status?: AnalysisStatus;
}) {
  return (
    <AppCard as="section" aria-label="Zone distribution" bodyClassName="gap-4">
      <CardHeader className="mb-3" title="Zone distribution" />
      <ActivityOutputStatus status={status} label="Heart-rate zone analysis">
        {zones.length > 0 ? (
          <div className="space-y-3">
            {zones.map((zone, index) => (
              <ActivityZoneRow key={zone.zone} zone={zone} index={index} />
            ))}
          </div>
        ) : (
          <ActivityEmptyState>
            No heart-rate zone distribution is available for this activity.
          </ActivityEmptyState>
        )}
      </ActivityOutputStatus>
    </AppCard>
  );
}
