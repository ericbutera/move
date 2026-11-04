"use client";

import ActivityDetailHeader from "./ActivityDetailHeader";
import ActivityMetricsSummary from "./ActivityMetricsSummary";
import ActivityDataCard from "./ActivityDataCard";
import ActivityRouteMap from "./ActivityRouteMap";
import ActivityAchievementHighlights from "./ActivityAchievementHighlights";
import ActivityAnalysisSections from "./ActivityAnalysisSections";
import { useApi } from "@/lib/useApi";

export default function ActivityDetail({ id }: { id: string }) {
  const query = useApi().useQuery("get", "/activities/{id}", {
    params: { path: { id } },
  });
  if (query.isPending) return <p role="status">Loading activity…</p>;
  if (query.isError) return <p role="alert">Activity unavailable.</p>;
  const activity = query.data;
  return (
    <section className="space-y-4">
      <ActivityDetailHeader activity={activity} />
      <ActivityAchievementHighlights activity={activity} />
      <ActivityMetricsSummary activity={activity} />
      <ActivityDataCard activity={activity} />
      <ActivityRouteMap activity={activity} />
      <ActivityAnalysisSections key={id} id={id} />
    </section>
  );
}
