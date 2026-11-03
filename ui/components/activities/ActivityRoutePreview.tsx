"use client";

import type { ActivitySummary } from "@/lib/activitySummary";
import { routePreviewPath } from "@/lib/routePreview";
import { useActivityRoute } from "@/lib/useActivityRoute";
import ActivityRouteImage from "./ActivityRouteImage";

export default function ActivityRoutePreview({
  activity,
}: {
  activity: ActivitySummary;
}) {
  const query = useActivityRoute(activity);
  const path = query.data ? routePreviewPath(query.data) : "";
  let message = "No route";
  if (activity.has_route)
    message = query.isPending ? "Loading route…" : "Route preview unavailable";
  // Enhanced MapRendererImage awaits Move's basemap snapshot integration.
  return (
    <ActivityRouteImage path={path} title={activity.title} message={message} />
  );
}
