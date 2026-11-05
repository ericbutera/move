"use client";
import { useApi } from "./useApi";
export function useActivityMapData(id: string) {
  return useApi().useQuery(
    "get",
    "/activities/{id}/map",
    { params: { path: { id } } },
    {
      refetchInterval: (query) => {
        if (query.state.status === "error") return false;
        const data = query.state.data;
        return data?.segments.status === "pending" ||
          data?.climbs.status === "pending"
          ? 1500
          : false;
      },
    },
  );
}
