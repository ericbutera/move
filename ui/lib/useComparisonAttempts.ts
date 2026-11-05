"use client";
import { useMemo } from "react";
import { useApi } from "./useApi";
import type { Attempt } from "./segmentDetail";
const NO_EFFORTS: Attempt[] = [];
export function useComparisonAttempts(id: string, ids: string) {
  const query = useApi().useQuery(
    "get",
    "/segments/{id}/comparison",
    { params: { path: { id }, query: { efforts: ids } } },
    { enabled: ids.length > 0, placeholderData: (previous) => previous },
  );
  const efforts = useMemo(
    () =>
      (query.data?.efforts ?? NO_EFFORTS).filter((effort) =>
        ids.split(",").includes(effort.id),
      ),
    [query.data, ids],
  );
  return {
    efforts,
    loading: ids.length > 0 && query.isPending,
    error: ids.length > 0 && query.isError,
  };
}
