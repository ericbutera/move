"use client";
import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { useConfig } from "../config-context";
import { listUploads, uploadActive } from "./historyApi";

export function useUploadHistory(userID: string) {
  const [page, setPage] = useState(1);
  const { API_URL } = useConfig();
  const query = useQuery({
    queryKey: ["uploads", userID, API_URL, page],
    queryFn: ({ signal }) => listUploads(API_URL, page, signal),
    refetchInterval: (q) =>
      q.state.data?.data.some(uploadActive) ? 2000 : false,
  });
  return { page, setPage, query };
}
