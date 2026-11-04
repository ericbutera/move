"use client";

import ActivityRouteDetails from "./ActivityRouteDetails";
import ActivityZoneDistribution from "./ActivityZoneDistribution";
import ActivitySignalsCard from "./ActivitySignalsCard";
import ActivityLapsCard from "./ActivityLapsCard";
import ActivityAnalysisError from "./ActivityAnalysisError";
import Pagination from "../ui/Pagination";
import { useActivityAnalysis } from "@/lib/useActivityAnalysis";

export default function ActivityAnalysisSections({ id }: { id: string }) {
  const { query, retry, effortPage, lapPage, paginate } =
    useActivityAnalysis(id);
  if (query.isPending) return <p role="status">Loading activity details…</p>;
  if (query.isError) return <ActivityAnalysisError onRetry={retry} />;
  return (
    <>
      <ActivityRouteDetails
        key={id}
        data={query.data}
        pagination={
          <Pagination
            page={effortPage}
            perPage={25}
            total={query.data.segment_effort_count ?? 0}
            onPageChange={(page) => paginate(page, "effort")}
          />
        }
      />
      <ActivityZoneDistribution zones={query.data.heart_rate_zones} />
      {query.data.views_error && <p role="alert">{query.data.views_error}</p>}
      {!query.data.views_ready && !query.data.views_error && (
        <p role="status">Preparing ride signals…</p>
      )}
      <ActivitySignalsCard
        key={`signals-${id}`}
        points={query.data.chart_points}
      />
      <ActivityLapsCard laps={query.data.laps} />
      <Pagination
        page={lapPage}
        perPage={25}
        total={query.data.lap_count ?? 0}
        onPageChange={(page) => paginate(page, "lap")}
      />
    </>
  );
}
