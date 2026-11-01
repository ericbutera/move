"use client";

import { useApi } from "../useApi";
import type { ActivityType } from "./types";

export function useActivities(activityType: ActivityType | "") {
  const $api = useApi();
  return $api.useInfiniteQuery(
    "get",
    "/activities",
    { params: { query: { activity_type: activityType || undefined } } },
    {
      initialPageParam: null,
      getNextPageParam: (page) => page.next_cursor || undefined,
    },
  );
}
