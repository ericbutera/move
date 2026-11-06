"use client";
import toast from "react-hot-toast";

import { useQueryClient } from "@tanstack/react-query";
import { useApi } from "./useApi";
import { AUTH_IDENTITY_PATH } from "./authRoutes";

export function useUnitPreferenceMutation() {
  const api = useApi();
  const client = useQueryClient();
  return api.useMutation("patch", "/account/preferences", {
    onSuccess: async () => {
      await Promise.all([
        client.invalidateQueries(api.queryOptions("post", AUTH_IDENTITY_PATH)),
        client.invalidateQueries(api.queryOptions("get", "/auth/current")),
      ]);
      toast.success("Display units saved.");
    },
  });
}
