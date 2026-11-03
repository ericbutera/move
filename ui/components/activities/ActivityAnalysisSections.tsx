"use client";

import AppCard from "../ui/AppCard";
import CardHeader from "../ui/CardHeader";
import ActivityRouteDetails from "./ActivityRouteDetails";
import ActivityZoneDistribution from "./ActivityZoneDistribution";
import ActivitySignalsCard from "./ActivitySignalsCard";
import ActivityLapsCard from "./ActivityLapsCard";
import { useApi } from "@/lib/useApi";

export default function ActivityAnalysisSections({ id }: { id: string }) {
  const query = useApi().useQuery("get", "/activities/{id}/analysis", {
    params: { path: { id } },
  });
  if (query.isPending) return <p role="status">Loading activity details…</p>;
  if (query.isError)
    return (
      <AppCard as="section" aria-label="Activity details">
        <CardHeader title="Activity details" />
        <p role="alert">Activity details could not be loaded.</p>
        <button
          type="button"
          className="btn btn-sm"
          onClick={() => void query.refetch()}
        >
          Try again
        </button>
      </AppCard>
    );
  return (
    <>
      <ActivityRouteDetails key={id} data={query.data} />
      <ActivityZoneDistribution zones={query.data.heart_rate_zones} />
      <ActivitySignalsCard
        key={`signals-${id}`}
        points={query.data.chart_points}
      />
      <ActivityLapsCard laps={query.data.laps} />
    </>
  );
}
