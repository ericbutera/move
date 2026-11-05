"use client";
import AppCard from "../ui/AppCard";
import CardHeader from "../ui/CardHeader";
import ActivityMapContent from "./ActivityMapContent";
import { useActivityMapData } from "@/lib/useActivityMapData";
import type { ActivitySummary } from "@/lib/activitySummary";
export default function ActivityRouteMap({
  activity,
}: {
  activity: ActivitySummary;
}) {
  const query = useActivityMapData(activity.id);
  return (
    <AppCard as="section" aria-label="Route map">
      <CardHeader className="mb-3" title="Route map" />
      <ActivityMapContent activity={activity} query={query} />
    </AppCard>
  );
}
