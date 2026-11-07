"use client";

import { useQueryClient } from "@tanstack/react-query";
import { useApi } from "./useApi";

export function useInvalidateAdmin() {
  const api = useApi();
  const cache = useQueryClient();
  return () =>
    Promise.all([
      cache.invalidateQueries({
        queryKey: api.queryOptions("get", "/admin/users").queryKey,
      }),
      cache.invalidateQueries({
        queryKey: api.queryOptions("get", "/admin/activities").queryKey,
      }),
      cache.invalidateQueries({
        queryKey: api.queryOptions("get", "/admin/feature-flags").queryKey,
      }),
      cache.invalidateQueries({
        queryKey: api.queryOptions("get", "/admin/integrations/receipts")
          .queryKey,
      }),
      cache.invalidateQueries({
        queryKey: api.queryOptions("get", "/admin/integrations/strava/users")
          .queryKey,
      }),
    ]);
}
