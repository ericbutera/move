"use client";
import { useEffect, useRef } from "react";
import { useApi } from "./useApi";
import { useInvalidateSegment } from "./useInvalidateSegment";
import {
  SEGMENT_STATUS_REFRESH_MS,
  segmentResultsChanged,
} from "./segmentProcessing";
import type { Segment } from "./segments";

export function useSegment(id: string) {
  const query = useApi().useQuery(
    "get",
    "/segments/{id}",
    {
      params: { path: { id } },
    },
    {
      enabled: Boolean(id),
      refetchInterval: (current) =>
        current.state.status === "error" ? false : SEGMENT_STATUS_REFRESH_MS,
    },
  );
  const previous = useRef<Segment | undefined>(undefined);
  const invalidate = useInvalidateSegment(id);
  useEffect(() => {
    const changed = segmentResultsChanged(previous.current, query.data);
    previous.current = query.data;
    if (changed) void invalidate();
  }, [query.data, invalidate]);
  return query;
}
