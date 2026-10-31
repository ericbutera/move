"use client";
import { useRouter } from "next/navigation";
import { useEffect } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useConfig } from "../config-context";
import { activityKeys } from "../activities/types";
import { importDetails, importActive, submitImport } from "./importApi";

export function useUploadHistoryDetail(userID: string, id: string) {
  const router = useRouter();
  const client = useQueryClient();
  const { API_URL } = useConfig();
  const queryKey = ["upload-details", userID, API_URL, id];
  const query = useQuery({
    queryKey,
    queryFn: ({ signal }) => importDetails(API_URL, id, signal),
    refetchInterval: (q) =>
      q.state.data && importActive(q.state.data) ? 1500 : false,
  });
  const action = useMutation({
    mutationFn: () => {
      const fileID = query.data?.file_id;
      if (!fileID)
        throw new Error("Upload the original activity file to try again.");
      return submitImport(API_URL, fileID, new AbortController().signal);
    },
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
