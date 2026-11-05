"use client";
import { useQueryClient } from "@tanstack/react-query";
import { useApi } from "./useApi";
import { activityAnalysisKeys } from "./activityQueryKeys";
// Segment edits affect saved detail pages across the owner's activity history.
export function useInvalidateActivityAnalyses() {
  const api = useApi();
  const cache = useQueryClient();
  return () =>
    Promise.all(
      activityAnalysisKeys(api, "").map((queryKey) =>
        cache.invalidateQueries({ queryKey: queryKey.slice(0, 2) }),
      ),
    );
}
