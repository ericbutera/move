"use client";
import { useRouter } from "next/navigation";
import { useEffect } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useConfig } from "../config-context";
import { activityKeys } from "../activities/types";
import { uploadDetails, uploadActive } from "./historyApi";
import { submitImport } from "./importApi";

export function useUploadHistoryDetail(userID: string, id: string) {
  const router = useRouter();
  const client = useQueryClient();
  const { API_URL } = useConfig();
  const queryKey = ["upload-details", userID, API_URL, id];
  const query = useQuery({
    queryKey,
    queryFn: ({ signal }) => uploadDetails(API_URL, id, signal),
    refetchInterval: (q) =>
      q.state.data && uploadActive(q.state.data) ? 1500 : false,
  });
  const action = useMutation({
    mutationFn: () =>
      submitImport(API_URL, query.data!.file_id, new AbortController().signal),
    onSuccess: (command) => {
      void client.invalidateQueries({ queryKey: ["uploads", userID] });
      router.push(`/uploads/${command.id}`);
    },
  });
  const imported = query.data?.status === "imported";
  useEffect(() => {
    if (imported)
      void client.invalidateQueries({ queryKey: activityKeys(userID) });
  }, [client, userID, imported]);
  return { query, action };
}
