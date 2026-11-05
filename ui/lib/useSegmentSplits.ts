"use client";
import { useState } from "react";
import { useSearchParams } from "next/navigation";
import type { SplitCount } from "./segmentSplits";
import { useApi } from "./useApi";
export function useSegmentSplits(id: string) {
  const [count, setCount] = useState<SplitCount>(10);
  const selected = useSearchParams()
    .get("efforts")
    ?.split(",")
    .filter(Boolean)[0];
  const api = useApi();
  const query = api.useQuery("get", "/segments/{id}/splits", {
    params: {
      path: { id },
      query: { split_count: count, effort_id: selected },
    },
  });
  const route = api.useQuery("get", "/segments/{id}/route", {
    params: { path: { id } },
  });
  return { query, route, count, setCount };
}
