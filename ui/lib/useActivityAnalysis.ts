"use client";

import { useState } from "react";
import { useApi } from "./useApi";
import { analysisRefetchInterval } from "./activityAnalysis";

export function useActivityAnalysis(id: string) {
  const [recordingID, setRecordingID] = useState<string>();
  const [pages, setPages] = useState({ effort: 1, lap: 1, climb: 1 });
  const query = useApi().useQuery(
    "get",
    "/activities/{id}/analysis",
    {
      params: {
        path: { id },
        query: {
          effort_page: pages.effort,
          lap_page: pages.lap,
          climb_page: pages.climb,
          recording_id: recordingID,
        },
      },
    },
    {
      staleTime: 0,
      refetchOnWindowFocus: true,
      refetchInterval: (query) =>
        query.state.status === "error"
          ? false
          : analysisRefetchInterval(query.state.data),
    },
  );
  function retry() {
    setRecordingID(undefined);
    setPages({ effort: 1, lap: 1, climb: 1 });
    const firstPages = Object.values(pages).every((page) => page === 1);
    if (recordingID === undefined && firstPages) void query.refetch();
  }
  function paginate(page: number, kind: keyof typeof pages) {
    setRecordingID(query.data?.recording_id);
    setPages((current) => ({ ...current, [kind]: page }));
  }
  return { query, retry, pages, paginate };
}
