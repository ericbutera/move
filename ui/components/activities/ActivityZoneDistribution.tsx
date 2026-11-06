import ActivityZoneSummary from "./ActivityZoneSummary";
import type { ActivityAnalysis } from "@/lib/activityAnalysis";
import AppCard from "../ui/AppCard";
import CardHeader from "../ui/CardHeader";
import ActivityEmptyState from "./ActivityEmptyState";
import ActivityZoneRow from "./ActivityZoneRow";
import ActivityOutputStatus from "./ActivityOutputStatus";
import type { AnalysisStatus, HeartRateZone } from "@/lib/activityAnalysis";

export default function ActivityZoneDistribution({
  zones,
  status = "ready",
  summary,
  error,
}: {
  zones: HeartRateZone[];
  status?: AnalysisStatus;
  summary?: ActivityAnalysis["heart_rate_zone_summary"];
  error?: string;
}) {
  return (
    <AppCard as="section" aria-label="Zone distribution" bodyClassName="gap-4">
      <CardHeader className="mb-3" title="Zone distribution" />
      <ActivityZoneSummary summary={summary} />
      <ActivityOutputStatus
        status={status}
        error={error}
        label="Heart-rate zone analysis"
      >
        {zones.length > 0 ? (
          <div className="space-y-3">
            {zones.map((zone, index) => (
              <ActivityZoneRow key={zone.zone} zone={zone} index={index} />
            ))}
          </div>
        ) : (
          <ActivityEmptyState>
            {summary?.ceilings_bpm.length && summary.classified_seconds === 0
              ? "No usable timed heart-rate readings are available for this activity."
              : "No heart-rate zone distribution is available for this activity."}
          </ActivityEmptyState>
        )}
      </ActivityOutputStatus>
    </AppCard>
  );
}
