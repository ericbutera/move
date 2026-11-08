"use client";
import { alphabeticalSegments } from "./segments";
import { useApi } from "./useApi";
import { useRemainingQueryPages } from "./useRemainingQueryPages";
export function useSegmentChoices() {
  const query = useApi().useInfiniteQuery(
    "get",
    "/segments",
    { params: { query: { limit: 100 } } },
    {
      initialPageParam: "",
      getNextPageParam: (page) => page.next_cursor || undefined,
    },
  );
  useRemainingQueryPages(query);
  const segments = alphabeticalSegments(
    query.data?.pages.flatMap((page) => page.segments) ?? [],
  );
  return { query, segments };
}
