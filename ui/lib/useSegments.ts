"use client";

import { useState } from "react";
import { useSegmentPage } from "./useSegmentPage";
import { useCursorPagination } from "./useCursorPagination";

export function useSegments() {
  const pages = useCursorPagination();
  const [search, setSearch] = useState("");
  const [mode, setMode] = useState<"" | "xc" | "dh">("");
  const query = useSegmentPage(search, mode, pages.cursor);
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
