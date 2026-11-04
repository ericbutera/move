import AppCard from "../ui/AppCard";
import CardHeader from "../ui/CardHeader";
import ActivityOutputStatus from "./ActivityOutputStatus";
import ActivitySignalLayers from "./ActivitySignalLayers";
import type { AnalysisStatus, ChartPoint } from "@/lib/activityAnalysis";

export default function ActivitySignalsCard({
  points,
  status = "ready",
  error,
}: {
  points: ChartPoint[];
  status?: AnalysisStatus;
  error?: string;
}) {
  return (
    <AppCard as="section" aria-label="Ride signals">
      <CardHeader className="mb-3" title="Ride signals" />
      <ActivityOutputStatus
        status={status}
        label="Ride signal analysis"
        error={error}
      >
        <ActivitySignalLayers points={points} />
      </ActivityOutputStatus>
    </AppCard>
  );
}
