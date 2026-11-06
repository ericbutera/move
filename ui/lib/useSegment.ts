"use client";
import { useEffect, useRef } from "react";
import { useApi } from "./useApi";
import { useInvalidateSegment } from "./useInvalidateSegment";
import { segmentResultsChanged } from "./segmentProcessing";
import type { Segment } from "./segments";

export function useSegment(id: string) {
  const query = useApi().useQuery(
    "get",
    "/segments/{id}",
    {
      params: { path: { id } },
    },
    {
      staleTime: 0,
      refetchOnWindowFocus: true,
      enabled: Boolean(id),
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
