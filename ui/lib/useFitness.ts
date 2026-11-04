"use client";

import { useState } from "react";
import { useApi } from "./useApi";
import { fitnessBounds } from "./fitness";

export function useFitness() {
  const api = useApi();
  const [months, setMonths] = useState(6);
  const query = api.useQuery(
    "get",
    "/fitness",
    { params: { query: fitnessBounds(months, new Date()) } },
    {
      staleTime: 0,
      refetchInterval: 60000,
    },
  );
  const rebuild = api.useMutation("post", "/fitness/rebuild", {
    onSuccess: () => {
      void query.refetch();
    },
  });
  return { months, setMonths, query, rebuild };
}
