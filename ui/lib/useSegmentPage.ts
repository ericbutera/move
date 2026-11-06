"use client";
import { useApi } from "./useApi";

export function useSegmentPage(
  search: string,
  mode: "" | "xc" | "dh",
  cursor: string,
) {
  return useApi().useQuery(
    "get",
    "/segments",
    {
      params: {
        query: { limit: 25, cursor: cursor || undefined, search, mode },
      },
    },
    {
      staleTime: 0,
      refetchOnWindowFocus: true,
    },
  );
}
