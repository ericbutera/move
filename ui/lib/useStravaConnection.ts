"use client";

import { useMutation, useQuery } from "@tanstack/react-query";
import { useAuth } from "./auth";
import { useConfig } from "./config-context";
import { connectStrava, getStravaConnection } from "./stravaApi";

export function useStravaConnection() {
  const { user } = useAuth();
  const { API_URL } = useConfig();
  const status = useQuery({
    queryKey: ["strava-connection", user?.id],
    queryFn: () => getStravaConnection(API_URL),
    enabled: Boolean(user),
  });
  const connect = useMutation({
    mutationFn: async () =>
      window.location.assign(await connectStrava(API_URL)),
  });
  return { status, connect };
}
