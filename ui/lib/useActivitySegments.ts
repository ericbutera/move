"use client";
import { useState } from "react";
import { useApi } from "./useApi";
import { segmentRefetchInterval } from "./activitySegments";
export function useActivitySegments(id: string, recordingID: string) {
  const [page, setPage] = useState(1);
  const query = useApi().useQuery(
    "get",
    "/activities/{id}/segments",
    {
      params: { path: { id }, query: { page, recording_id: recordingID } },
    },
    {
      refetchInterval: (query) =>
        query.state.status === "error"
          ? false
          : segmentRefetchInterval(query.state.data),
    },
  );
  return { query, page, setPage };
}
export function useActivitySegmentRuns(
  id: string,
  segmentID: string,
  recordingID: string,
) {
  const [page, setPage] = useState(1);
  const query = useApi().useQuery(
    "get",
    "/activities/{id}/segments/{segment_id}/efforts",
    {
      params: {
        path: { id, segment_id: segmentID },
        query: { page, recording_id: recordingID },
      },
    },
    {
      refetchInterval: (query) =>
        query.state.status === "error"
          ? false
          : segmentRefetchInterval(query.state.data),
    },
  );
  return { query, page, setPage };
}
