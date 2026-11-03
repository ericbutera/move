"use client";

import { useCallback } from "react";
import { useApi } from "./useApi";
import { useActivitySport } from "./useActivitySport";

export function useActivityFeed() {
  const api = useApi();
  const { sport, selectSport } = useActivitySport();
  const query = api.useInfiniteQuery(
    "get",
    "/activities",
    { params: { query: { limit: 10, sport } } },
    {
      initialPageParam: "",
      pageParamName: "cursor",
      getNextPageParam: (page) => page.next_cursor || undefined,
    },
  );
  const fetchNextPage = query.fetchNextPage;
  const loadMore = useCallback(() => {
    void fetchNextPage({ cancelRefetch: false });
  }, [fetchNextPage]);
  return {
    query,
    sport,
    selectSport,
    loadMore,
    activities: query.data?.pages.flatMap((page) => page.activities) ?? [],
  };
}
