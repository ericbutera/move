"use client";

import type { ActivitySummary } from "@/lib/activitySummary";
import { routePreviewPath } from "@/lib/routePreview";
import { useApi } from "@/lib/useApi";
import ActivityRouteImage from "./ActivityRouteImage";

export default function ActivityRoutePreview({
  activity,
}: {
  activity: ActivitySummary;
}) {
  const api = useApi();
  const query = api.useQuery(
    "get",
    "/activities/{id}/route",
    { params: { path: { id: activity.id } } },
    { enabled: activity.has_route },
  );
  const path = query.data ? routePreviewPath(query.data) : "";
  let message = "No route";
  if (activity.has_route)
    message = query.isPending ? "Loading route…" : "Route preview unavailable";
  // Enhanced MapRendererImage awaits Move's basemap snapshot integration.
  return (
    <ActivityRouteImage path={path} title={activity.title} message={message} />
  );
}
