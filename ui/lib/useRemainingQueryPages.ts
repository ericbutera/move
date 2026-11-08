"use client";
import { useEffect } from "react";
type Pages = {
  hasNextPage: boolean;
  isFetching: boolean;
  isError: boolean;
  fetchNextPage: () => Promise<unknown>;
};
export function useRemainingQueryPages({
  hasNextPage,
  isFetching,
  isError,
  fetchNextPage,
}: Pages) {
  useEffect(() => {
    if (hasNextPage && !isFetching && !isError) void fetchNextPage();
  }, [hasNextPage, isFetching, isError, fetchNextPage]);
}
