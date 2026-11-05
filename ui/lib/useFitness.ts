"use client";

import { useState } from "react";
import { useApi } from "./useApi";
import { fitnessBounds, type FitnessRangeValue } from "./fitness";

export function useFitness() {
  const api = useApi();
  const [range, setRange] = useState<FitnessRangeValue>(6);
  const query = api.useQuery(
    "get",
    "/fitness",
    { params: { query: fitnessBounds(range, new Date()) } },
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
  return { range, setRange, query, rebuild };
}
