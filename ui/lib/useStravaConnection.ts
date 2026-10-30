"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useAuth } from "./auth";
import { useConfig } from "./config-context";
import {
  connectStrava,
  disconnectStrava,
  getStravaConnection,
} from "./stravaApi";

export function useStravaConnection() {
  const { user } = useAuth();
  const { API_URL } = useConfig();
  const client = useQueryClient();
  const queryKey = ["strava-connection", user?.id];
  const status = useQuery({
    queryKey,
    queryFn: () => getStravaConnection(API_URL),
    enabled: Boolean(user),
  });
  const connect = useMutation({
    mutationFn: async () =>
      window.location.assign(await connectStrava(API_URL)),
  });
  const disconnect = useMutation({
    mutationFn: () => disconnectStrava(API_URL),
    onSettled: () => client.invalidateQueries({ queryKey }),
  });
  return { status, connect, disconnect };
}
