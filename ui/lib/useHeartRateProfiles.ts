"use client";

import { useState } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { useApi } from "./useApi";
import type { components } from "./openapi";

export type HeartRateProfile = components["schemas"]["HeartRateProfile"];

export function useHeartRateProfiles() {
  const [page, setPage] = useState(1);
  const [selected, select] = useState<HeartRateProfile>();
  const query = useApi().useQuery("get", "/account/heart-rate-zones", {
    params: { query: { page, limit: 25 } },
  });
  return { query, page, setPage, selected, select };
}

export function useSaveHeartRateProfile(
  onSaved: (profile: HeartRateProfile) => void,
) {
  const api = useApi(),
    client = useQueryClient();
  return api.useMutation("patch", "/account/heart-rate-zones", {
    onSuccess: async (profile) => {
      onSaved(profile);
      await client.invalidateQueries(
        api.queryOptions("get", "/account/heart-rate-zones"),
      );
    },
  });
}

export function heartRateProfileBody(
  data: FormData,
  disabled: boolean,
): HeartRateProfile {
  return {
    effective_date: String(data.get("effective_date") ?? ""),
    ceilings_bpm: disabled
      ? []
      : [1, 2, 3, 4].map((zone) => Number(data.get(`ceiling_${zone}`))),
  };
}
