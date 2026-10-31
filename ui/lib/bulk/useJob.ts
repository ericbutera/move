"use client";
import { useEffect, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useConfig } from "../config-context";
import { activityKeys } from "../activities/types";
import { progress, items, start, pollInterval } from "./api";

export function useJob(owner: string, id: string) {
  const [page, setPage] = useState(1);
  const [accepted, setAccepted] = useState<string | null>(null);
  const { API_URL } = useConfig();
  const client = useQueryClient();
  const job = useQuery({
    queryKey: ["bulk-job", owner, API_URL, id],
    queryFn: ({ signal }) => progress(API_URL, id, signal),
    refetchInterval: (query) => pollInterval(query.state.data, accepted),
  });
  const results = useQuery({
    queryKey: ["bulk-items", owner, API_URL, id, page, job.data?.processed],
    queryFn: () => items(API_URL, id, page),
    enabled: Boolean(job.data?.inventoried),
  });
  const action = useMutation({
    mutationFn: () => start(API_URL, id),
    onSuccess: (result) => {
      setAccepted(result.attempt_id);
      return client.invalidateQueries({ queryKey: ["bulk-job", owner] });
    },
  });
  const imported = job.data?.imported;
  useSavedActivityRefresh(owner, imported);
  return {
    job,
    results,
    action,
    page,
    setPage,
    waiting: Boolean(accepted && job.data?.attempt_id !== accepted),
  };
}

function useSavedActivityRefresh(owner: string, imported: number | undefined) {
  const client = useQueryClient();
  useEffect(() => {
    if (imported)
      void client.invalidateQueries({ queryKey: activityKeys(owner) });
  }, [client, owner, imported]);
}
