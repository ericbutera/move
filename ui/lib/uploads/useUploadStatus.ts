"use client";

import { useEffect, useRef, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { activityKeys, type ImportCommand } from "../activities/types";
import { useConfig } from "../config-context";
import { importStatus, submitImport } from "./importApi";

export function useUploadStatus(owner: string) {
  const { API_URL } = useConfig();
  const client = useQueryClient();
  const [selection, setSelection] = useState<string | null>(null);
  const controller = useRef<AbortController | null>(null);
  useEffect(() => () => controller.current?.abort(), []);
  const action = useMutation({
    mutationFn: async (sourceID: string) => {
      controller.current?.abort();
      const request = new AbortController();
      controller.current = request;
      const command = await submitImport(API_URL, sourceID, request.signal);
      if (!request.signal.aborted) setSelection(command.id);
      return command;
    },
  });
  const status = useQuery({
    queryKey: ["upload-status", owner, API_URL, selection],
    queryFn: ({ signal }) => importStatus(API_URL, selection!, signal),
    enabled: selection !== null && !action.isPending,
    refetchInterval: (query) =>
      query.state.data?.status === "processing" ? 1500 : false,
    retry: false,
  });
  const published = status.data?.status === "imported";
  useEffect(() => {
    if (published)
      void client.invalidateQueries({ queryKey: activityKeys(owner) });
  }, [client, owner, published]);
  return {
    action,
    status,
    watch: (command: ImportCommand) => setSelection(command.id),
  };
}
