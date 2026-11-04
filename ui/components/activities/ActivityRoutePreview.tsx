"use client";

import type { ActivitySummary } from "@/lib/activitySummary";
import { routePreviewPath } from "@/lib/routePreview";
import { useActivityRoute } from "@/lib/useActivityRoute";
import { routeDisplayMessage } from "@/lib/routeDisplay";
import ActivityRouteImage from "./ActivityRouteImage";

export default function ActivityRoutePreview({
  activity,
}: {
  activity: ActivitySummary;
}) {
  const query = useActivityRoute(activity);
  const path =
    query.data?.status === "ready" ? routePreviewPath(query.data) : "";
  let message = "No route";
  if (activity.has_route)
    message = query.isPending ? "Loading route…" : "Route preview unavailable";
  if (query.data) message = routeDisplayMessage(query.data);
  return (
    <ActivityRouteImage path={path} title={activity.title} message={message} />
  );
}
