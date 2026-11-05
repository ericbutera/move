"use client";
import { useMemo } from "react";
import { useSearchParams } from "next/navigation";
import { effortRouteParts } from "./effortRoute";
import { useApi } from "./useApi";
export function useActivityEffort(activityId: string) {
  const params = useSearchParams();
  const segment = params.get("segment") ?? "",
    efforts = params.get("efforts") ?? "";
  const query = useApi().useQuery(
    "get",
    "/segments/{id}/comparison",
    { params: { path: { id: segment }, query: { efforts } } },
    { enabled: !!segment && !!efforts && !params.has("climb") },
  );
  const overlay = useMemo(
    () => ({
      parts: (query.data?.efforts ?? [])
        .filter((effort) => effort.activity_id === activityId)
        .flatMap((effort) => effortRouteParts(effort.points)),
    }),
    [query.data, activityId],
  );
  return { overlay, error: query.isError, selected: !!segment && !!efforts };
}
