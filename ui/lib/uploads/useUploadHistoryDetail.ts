"use client";

import { useEffect } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { useApi } from "../useApi";
import { importActive } from "./importApi";
import { useImportRetry } from "./useImportRetry";

export function useUploadHistoryDetail(id: string) {
  const client = useQueryClient();
  const $api = useApi();
  const query = $api.useQuery(
    "get",
    "/activities/imports/{id}",
    { params: { path: { id } } },
    {
      refetchInterval: (q) =>
        q.state.data && importActive(q.state.data) ? 1500 : false,
    },
  );
  const action = useImportRetry(query.data?.activity_file_id);
  const imported = query.data?.status === "imported";
  useEffect(() => {
    if (imported)
      void client.invalidateQueries($api.queryOptions("get", "/activities"));
  }, [client, $api, imported]);
  return { query, action };
}
