"use client";
import { useApi } from "./useApi";
export function useActivityMapData(id: string) {
  return useApi().useQuery(
    "get",
    "/activities/{id}/map",
    { params: { path: { id } } },
    {
      staleTime: 0,
      refetchOnWindowFocus: true,
    },
  );
}
