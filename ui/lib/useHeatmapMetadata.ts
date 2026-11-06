"use client";
import { useApi } from "./useApi";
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
      staleTime: 0,
      refetchOnWindowFocus: true,
    },
  );
}
