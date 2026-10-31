"use client";

import { useEffect, useRef, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { activityKeys } from "../activities/types";
import { useConfig } from "../config-context";
import { importStatus, submitImport, type ImportSelection } from "./importApi";

export function useUploadStatus(userID: string) {
  const { API_URL } = useConfig();
  const client = useQueryClient();
  const [selection, setSelection] = useState<ImportSelection | null>(null);
  const controller = useRef<AbortController | null>(null);
  useEffect(() => () => controller.current?.abort(), []);
  const action = useMutation({
    mutationFn: async (next: ImportSelection) => {
      controller.current?.abort();
      const request = new AbortController();
      controller.current = request;
      const command = await submitImport(API_URL, next, request.signal);
      if (!request.signal.aborted) setSelection(next);
      return command;
    },
  });
  const status = useQuery({
    queryKey: ["upload-status", userID, API_URL, selection],
    queryFn: ({ signal }) => importStatus(API_URL, selection!, signal),
    enabled: selection !== null && !action.isPending,
    refetchInterval: (query) =>
      query.state.data?.status === "processing" ? 1500 : false,
    retry: false,
  });
  const published = status.data?.status === "imported";
  useEffect(() => {
    if (published)
      void client.invalidateQueries({ queryKey: activityKeys(userID) });
  }, [client, userID, published]);
  return {
    action,
    status,
    watch: (id: string) => setSelection({ id, allowDuplicates: false }),
  };
}
