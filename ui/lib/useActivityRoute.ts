"use client";

import { useApi } from "./useApi";
import type { ActivitySummary } from "./activitySummary";

export function useActivityRoute(activity: ActivitySummary) {
  return useApi().useQuery(
    "get",
    "/activities/{id}/route",
    { params: { path: { id: activity.id } } },
    { enabled: activity.has_route },
  );
}
