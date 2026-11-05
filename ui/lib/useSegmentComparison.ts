"use client";
import { useApi } from "./useApi";
import { useEffortSelection } from "./useEffortSelection";
import { useComparisonAttempts } from "./useComparisonAttempts";
import type { SegmentPoint } from "./segmentDetail";
const NO_POINTS: SegmentPoint[] = [];
export function useSegmentComparison(id: string) {
  const api = useApi(),
    selection = useEffortSelection(id);
  const segment = api.useQuery("get", "/segments/{id}", {
    params: { path: { id } },
  });
  const route = api.useQuery("get", "/segments/{id}/route", {
    params: { path: { id } },
  });
  const comparison = useComparisonAttempts(id, selection.selected.join(","));
  return {
    selection,
    title: segment.data?.title ?? "Race viewer",
    points: route.data ?? NO_POINTS,
    efforts: comparison.efforts,
    loading:
      selection.isLoading ||
      segment.isPending ||
      route.isPending ||
      comparison.loading,
    error:
      selection.isError || segment.isError || route.isError || comparison.error,
  };
}
