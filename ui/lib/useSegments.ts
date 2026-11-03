"use client";

import { useState } from "react";
import { useApi } from "./useApi";
import { useCursorPagination } from "./useCursorPagination";

export function useSegments() {
  const api = useApi();
  const pages = useCursorPagination();
  const [search, setSearch] = useState("");
  const [mode, setMode] = useState<"" | "xc" | "dh">("");
  const query = api.useQuery("get", "/segments", {
    params: {
      query: { limit: 25, cursor: pages.cursor || undefined, search, mode },
    },
  });
  function filter(text: string, type: "" | "xc" | "dh") {
    setSearch(text);
    setMode(type);
    pages.reset();
  }
  return {
    query,
    search,
    mode,
    filter,
    pagination: {
      page: pages.page,
      cursor: {
        knownPages: pages.knownPages,
        hasNextPage: !!query.data?.next_cursor,
      },
      disabled: query.isFetching,
      onPageChange: (page: number) =>
        pages.navigate(page, query.data?.next_cursor),
    },
    reset: pages.reset,
  };
}
