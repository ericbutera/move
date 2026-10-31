"use client";
import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { useConfig } from "../config-context";
import { history } from "./api";

export function useHistory(owner: string) {
  const [page, setPage] = useState(1);
  const { API_URL } = useConfig();
  const query = useQuery({
    queryKey: ["bulk-history", owner, API_URL, page],
    queryFn: ({ signal }) => history(API_URL, page, signal),
    refetchInterval: 5000,
  });
  return { query, page, setPage };
}
