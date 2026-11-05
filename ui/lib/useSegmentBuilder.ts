"use client";
import { useState } from "react";
import { useApi } from "./useApi";
export function useSegmentBuilder(id: string, editing = false) {
  const [page, setPage] = useState(1);
  const query = useApi().useQuery(
    "get",
    editing
      ? "/segments/{id}/builder-source"
      : "/activities/{id}/segment-source",
    { params: { path: { id }, query: { page } } },
    {
      staleTime: Infinity,
      refetchOnWindowFocus: false,
      refetchInterval: (query) =>
        query.state.data?.status === "pending" ? 1500 : false,
    },
  );
  return { query, page, setPage };
}
