"use client";
import { useQueryClient } from "@tanstack/react-query";
import { useInvalidateActivityAnalyses } from "./useInvalidateActivityAnalyses";
import { useApi } from "./useApi";
import { segmentResultKeys } from "./segmentQueryKeys";

export function useInvalidateSegment(id?: string) {
  const api = useApi();
  const cache = useQueryClient();
  const invalidateAnalyses = useInvalidateActivityAnalyses();
  return () =>
    Promise.all([
      cache.invalidateQueries({
        queryKey: api.queryOptions("get", "/segments").queryKey,
      }),
      ...(id ? segmentResultKeys(api, id) : []).map((queryKey) =>
        cache.invalidateQueries({ queryKey }),
      ),
      invalidateAnalyses(),
    ]);
}
