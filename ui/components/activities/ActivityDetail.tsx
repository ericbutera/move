"use client";

import Link from "next/link";
import AppCard from "../ui/AppCard";
import CardHeader from "../ui/CardHeader";
import ActivityDetailHeader from "./ActivityDetailHeader";
import ActivityMetricsSummary from "./ActivityMetricsSummary";
import ActivityDataCard from "./ActivityDataCard";
import ActivityRoutePreview from "./ActivityRoutePreview";
import { useApi } from "@/lib/useApi";

export default function ActivityDetail({ id }: { id: string }) {
  const api = useApi();
  const query = api.useQuery("get", "/activities/{id}", {
    params: { path: { id } },
  });
  if (query.isPending) return <p role="status">Loading activity…</p>;
  if (query.isError) return <p role="alert">Activity unavailable.</p>;
  const activity = query.data;
  return (
    <section className="space-y-4">
      <Link className="link" href="/activities">
        Your activities
      </Link>
      <ActivityDetailHeader activity={activity} />
      <ActivityMetricsSummary activity={activity} />
      <ActivityDataCard activity={activity} />
      <AppCard as="section" aria-label="Route map">
        <CardHeader title="Route map" />
        <ActivityRoutePreview activity={activity} />
      </AppCard>
      {/* Interactive ActivityRouteMap, ActivityRouteDetails, TrainingProfileSnapshot,
          ActivitySignalsCard and ActivityLapsTable await Move's bounded reads and producers. */}
    </section>
  );
}
