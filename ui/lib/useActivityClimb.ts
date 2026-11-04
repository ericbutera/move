"use client";
import { useSearchParams } from "next/navigation";
import { useApi } from "./useApi";

export function useActivityClimb(activityId: string) {
  const climbId = useSearchParams().get("climb") ?? "";
  const query = useApi().useQuery(
    "get",
    "/activities/{id}/climbs/{climb_id}/route",
    {
      params: { path: { id: activityId, climb_id: climbId } },
    },
    { enabled: !!climbId },
  );
  return {
    selected: !!climbId,
    overlay: query.data,
    error: query.isError,
    pending: query.isPending,
  };
}
