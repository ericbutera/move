"use client";
import { useState } from "react";
import { useApi } from "./useApi";
export function useSegmentYearly(id: string) {
  const [page, setPage] = useState(1);
  const query = useApi().useQuery("get", "/segments/{id}/yearly-bests", {
    params: { path: { id }, query: { page } },
  });
  return { query, page, setPage };
}
