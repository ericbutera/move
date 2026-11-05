"use client";

import ActivityRouteSection from "./ActivityRouteSection";
import ActivityZoneDistribution from "./ActivityZoneDistribution";
import ActivitySignalsCard from "./ActivitySignalsCard";
import ActivityLapSection from "./ActivityLapSection";
import ActivityAnalysisError from "./ActivityAnalysisError";
import { useActivityAnalysis } from "@/lib/useActivityAnalysis";

export default function ActivityAnalysisSections({ id }: { id: string }) {
  const { query, retry, pages, paginate } = useActivityAnalysis(id);
  if (query.isPending) return <p role="status">Loading activity details…</p>;
  if (query.isError) return <ActivityAnalysisError onRetry={retry} />;
  return (
    <>
      <ActivityRouteSection
        key={query.data.recording_id}
        id={id}
        data={query.data}
        pages={pages}
        paginate={paginate}
      />
      <ActivityZoneDistribution
        zones={query.data.heart_rate_zones}
        summary={query.data.heart_rate_zone_summary}
        error={query.data.heart_rate_zones_error}
        status={query.data.status.heart_rate_zones}
      />
      <ActivitySignalsCard
        key={`signals-${id}`}
        points={query.data.chart_points}
        status={query.data.status.signals}
        error={query.data.views_error}
      />
      <ActivityLapSection
        data={query.data}
        page={pages.lap}
        onPageChange={(page) => paginate(page, "lap")}
      />
    </>
  );
}
