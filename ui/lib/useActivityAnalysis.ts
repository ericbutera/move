"use client";

import { useState } from "react";
import { useApi } from "./useApi";

export function useActivityAnalysis(id: string) {
  const [recordingID, setRecordingID] = useState<string>();
  const [effortPage, setEffortPage] = useState(1);
  const [lapPage, setLapPage] = useState(1);
  const query = useApi().useQuery(
    "get",
    "/activities/{id}/analysis",
    {
      params: {
        path: { id },
        query: {
          effort_page: effortPage,
          lap_page: lapPage,
          recording_id: recordingID,
        },
      },
    },
    {
      staleTime: 0,
      refetchOnWindowFocus: true,
      refetchInterval: (query) =>
        query.state.data?.matching_ready === false &&
        !query.state.data.matching_error
          ? 1500
          : false,
    },
  );
  function retry() {
    setRecordingID(undefined);
    setEffortPage(1);
    setLapPage(1);
    void query.refetch();
  }
  function paginate(page: number, kind: "effort" | "lap") {
    setRecordingID(query.data?.recording_id);
    if (kind === "effort") setEffortPage(page);
    else setLapPage(page);
  }
  return { query, retry, effortPage, lapPage, paginate };
}
