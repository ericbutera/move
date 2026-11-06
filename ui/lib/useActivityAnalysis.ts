"use client";

import { useState } from "react";
import { useApi } from "./useApi";
import { httpErrorStatus } from "./apiErrors";

const STALE_RECORDING_STATUS = 409;
const initialPages = { effort: 1, lap: 1, climb: 1, session: 1 };

export function useActivityAnalysis(id: string) {
  const [recordingID, setRecordingID] = useState<string>();
  const [pages, setPages] = useState(initialPages);
  const query = useAnalysisQuery(id, recordingID, pages);
  if (
    recordingID !== undefined &&
    httpErrorStatus(query.error) === STALE_RECORDING_STATUS
  ) {
    setRecordingID(undefined);
    setPages(initialPages);
  }
  function retry() {
    setRecordingID(undefined);
    setPages(initialPages);
    const firstPages = Object.values(pages).every((page) => page === 1);
    if (recordingID === undefined && firstPages) void query.refetch();
  }
  function paginate(page: number, kind: keyof typeof pages) {
    setRecordingID(query.data?.recording_id);
    setPages((current) => ({ ...current, [kind]: page }));
  }
  return { query, retry, pages, paginate };
}

function useAnalysisQuery(
  id: string,
  recordingID: string | undefined,
  pages: typeof initialPages,
) {
  return useApi().useQuery(
    "get",
    "/activities/{id}/analysis",
    {
      params: {
        path: { id },
        query: {
          effort_page: pages.effort,
          lap_page: pages.lap,
          session_page: pages.session,
          climb_page: pages.climb,
          recording_id: recordingID,
        },
      },
    },
    {
      staleTime: 0,
      refetchOnWindowFocus: true,
    },
  );
}
