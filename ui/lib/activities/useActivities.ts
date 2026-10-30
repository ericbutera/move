"use client";

import { useInfiniteQuery } from "@tanstack/react-query";
import { apiClient } from "../apiClient";
import { useConfig } from "../config-context";
import { activityKeys, type ActivityType } from "./types";

export function useActivities(owner: string, activityType: ActivityType | "") {
  const { API_URL } = useConfig();
  return useInfiniteQuery({
    queryKey: [...activityKeys(owner), API_URL, activityType],
    initialPageParam: undefined as string | undefined,
    queryFn: async ({ pageParam, signal }) => {
      const { data } = await apiClient(API_URL).GET("/activities", {
        params: {
          query: {
            cursor: pageParam,
            activity_type: activityType || undefined,
          },
        },
        signal,
      });
      if (!data) throw new Error("Activity response is missing.");
      return data;
    },
    getNextPageParam: (page) => page.next_cursor || undefined,
  });
}
