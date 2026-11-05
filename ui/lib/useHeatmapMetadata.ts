"use client";
import { useApi } from "./useApi";
const PREPARING_REFRESH_MS = 5_000;
const SAVED_REFRESH_MS = 30_000;
type Filters = { sport: string; from: string; to: string };
export function useHeatmapMetadata(filters: Filters) {
  return useApi().useQuery(
    "get",
    "/maps/heatmap",
    {
      params: {
        query: {
          sport: filters.sport || undefined,
          from: filters.from || undefined,
          to: filters.to || undefined,
        },
      },
    },
    {
      placeholderData: (previous) => previous,
      refetchInterval: (current) => {
        if (current.state.status === "error") return false;
        return current.state.data?.pending
          ? PREPARING_REFRESH_MS
          : SAVED_REFRESH_MS;
      },
    },
  );
}
