"use client";

import { useQueryClient } from "@tanstack/react-query";
import { useApi } from "./useApi";

export function useInvalidateActivity(id: string) {
  const api = useApi();
  const cache = useQueryClient();
  return async (deleted: boolean) => {
    const refetchType = deleted ? "none" : "active";
    await Promise.all([
      cache.invalidateQueries({
        queryKey: api.queryOptions("get", "/fitness").queryKey,
      }),
      cache.invalidateQueries({
        queryKey: api.queryOptions("get", "/activities").queryKey,
      }),
      cache.invalidateQueries({
        queryKey: api.queryOptions("get", "/activities/{id}", {
          params: { path: { id } },
        }).queryKey,
        refetchType,
      }),
      cache.invalidateQueries({
        queryKey: api.queryOptions("get", "/activities/{id}/route", {
          params: { path: { id } },
        }).queryKey,
        refetchType,
      }),
      cache.invalidateQueries({
        queryKey: api.queryOptions("get", "/activities/{id}/analysis", {
          params: { path: { id } },
        }).queryKey,
        refetchType,
      }),
      cache.invalidateQueries({
        queryKey: api.queryOptions("get", "/uploads/activities").queryKey,
      }),
    ]);
  };
}
