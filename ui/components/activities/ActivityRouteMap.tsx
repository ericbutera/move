"use client";

import { Suspense } from "react";
import ActivitySelectedEffortMap from "./ActivitySelectedEffortMap";
import AppCard from "../ui/AppCard";
import CardHeader from "../ui/CardHeader";
import { useActivityRoute } from "@/lib/useActivityRoute";
import { routeDisplayMessage } from "@/lib/routeDisplay";
import { routeMapBounds } from "@/lib/routeMapGeometry";
import type { ActivitySummary } from "@/lib/activitySummary";

export default function ActivityRouteMap({
  activity,
}: {
  activity: ActivitySummary;
}) {
  const query = useActivityRoute(activity);
  const route = query.data;
  let message = route
    ? routeDisplayMessage(route)
    : "This activity does not have enough stored route points for the map yet.";
  if (activity.has_route && query.isPending) message = "Loading route…";
  if (query.isError) message = "The activity route could not be loaded.";
  return (
    <AppCard as="section" aria-label="Route map">
      <CardHeader className="mb-3" title="Route map" />
      {route?.status === "ready" && routeMapBounds(route) ? (
        <div className="overflow-hidden border border-base-300 bg-base-200">
          {route.simplified && (
            <p role="status" className="p-3 text-sm">
              {message}
            </p>
          )}
          <Suspense fallback={<p>Loading route map…</p>}>
            <ActivitySelectedEffortMap route={route} activity={activity} />
          </Suspense>
        </div>
      ) : (
        <div className="alert mt-5">
          <p role={query.isError ? "alert" : "status"}>{message}</p>
        </div>
      )}
    </AppCard>
  );
}
