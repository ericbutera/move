"use client";
import { useQueryClient } from "@tanstack/react-query";
import { useApi } from "./useApi";
import {
  activityCollectionKeys,
  activityDetailKeys,
} from "./activityQueryKeys";
export function useInvalidateActivity(id: string) {
  const api = useApi(),
    cache = useQueryClient();
  return async (deleted: boolean) => {
    const refetchType = deleted ? "none" : "active";
    await Promise.all([
      ...activityCollectionKeys(api).map((queryKey) =>
        cache.invalidateQueries({ queryKey }),
      ),
      ...activityDetailKeys(api, id).map((queryKey) =>
        cache.invalidateQueries({ queryKey, refetchType }),
      ),
    ]);
  };
}
