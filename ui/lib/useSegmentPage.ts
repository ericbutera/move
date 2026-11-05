"use client";
import { useApi } from "./useApi";
import { SEGMENT_STATUS_REFRESH_MS } from "./segmentProcessing";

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
      refetchInterval: (query) =>
        query.state.status === "error" ? false : SEGMENT_STATUS_REFRESH_MS,
    },
  );
}
