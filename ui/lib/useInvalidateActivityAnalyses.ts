"use client";

import { useQueryClient } from "@tanstack/react-query";
import { useApi } from "./useApi";

// A segment mutation affects analysis pages across the owner's activity history.
export function useInvalidateActivityAnalyses() {
  const api = useApi();
  const cache = useQueryClient();
  const options = api.queryOptions("get", "/activities/{id}/analysis", {
    params: { path: { id: "" } },
  });
  return () =>
    cache.invalidateQueries({ queryKey: options.queryKey.slice(0, 2) });
}
