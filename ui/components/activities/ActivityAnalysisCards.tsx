import ActivityRouteSection from "./ActivityRouteSection";
import ActivityZoneDistribution from "./ActivityZoneDistribution";
import ActivitySignalsCard from "./ActivitySignalsCard";
import ActivitySessionSection from "./ActivitySessionSection";
import ActivityLapSection from "./ActivityLapSection";
import type { ActivityAnalysis } from "@/lib/activityAnalysis";
import type { useActivityAnalysis } from "@/lib/useActivityAnalysis";
type Props = Pick<
  ReturnType<typeof useActivityAnalysis>,
  "pages" | "paginate"
> & { id: string; data: ActivityAnalysis };
export default function ActivityAnalysisCards({
  id,
  data,
  pages,
  paginate,
}: Props) {
  return (
    <>
      <ActivityRouteSection
        key={data.recording_id}
        id={id}
        data={data}
        pages={pages}
        paginate={paginate}
      />
      <ActivityZoneDistribution
        zones={data.heart_rate_zones}
        summary={data.heart_rate_zone_summary}
        error={data.heart_rate_zones_error}
        status={data.status.heart_rate_zones}
      />
      <ActivitySignalsCard
        key={`signals-${id}`}
        points={data.chart_points}
        status={data.status.signals}
        error={data.views_error}
      />
      <ActivitySessionSection
        data={data}
        page={pages.session}
        onPageChange={(page) => paginate(page, "session")}
      />
      <ActivityLapSection
        data={data}
        page={pages.lap}
        onPageChange={(page) => paginate(page, "lap")}
      />
    </>
  );
}
