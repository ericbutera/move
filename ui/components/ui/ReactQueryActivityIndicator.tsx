"use client";

import { useIsFetching, useIsMutating } from "@tanstack/react-query";

export default function ReactQueryActivityIndicator() {
  const fetchingCount = useIsFetching();
  const mutatingCount = useIsMutating();
  if (fetchingCount + mutatingCount === 0) return null;
  return (
    <progress
      className="progress progress-primary fixed left-0 right-0 top-0 z-[100] h-1 w-full rounded-none"
      aria-label="Loading"
    />
  );
}
