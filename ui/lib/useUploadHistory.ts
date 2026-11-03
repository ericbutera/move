"use client";

import { useApi } from "./useApi";
import { uploadActive } from "./uploadPresentation";
import { useCompletedUploads } from "./useCompletedUploads";
import { useCursorPagination } from "./useCursorPagination";

export function useUploadHistory() {
  const api = useApi();
  const pages = useCursorPagination();
  const query = api.useQuery(
    "get",
    "/uploads/activities",
    { params: { query: { limit: 25, cursor: pages.cursor || undefined } } },
    {
      staleTime: 0,
      refetchInterval: (current) =>
        current.state.data?.uploads.some(uploadActive) ? 1500 : false,
    },
  );
  const uploads = query.data?.uploads ?? [];
  useCompletedUploads(uploads);
  return {
    query,
    uploads,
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
  };
}
