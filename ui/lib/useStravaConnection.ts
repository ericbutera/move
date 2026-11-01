"use client";

import { useQueryClient } from "@tanstack/react-query";
import { useApi } from "./useApi";

export function useStravaConnection() {
  const $api = useApi();
  const client = useQueryClient();
  const status = $api.useQuery("get", "/account/strava");
  const connect = $api.useMutation("post", "/account/strava/connect", {
    onSuccess: (connection) => window.location.assign(connection.url),
  });
  const disconnect = $api.useMutation("delete", "/account/strava", {
    onSettled: () =>
      client.invalidateQueries($api.queryOptions("get", "/account/strava")),
  });
  return {
    status,
    connect: { ...connect, mutate: () => connect.mutate({}) },
    disconnect: { ...disconnect, mutate: () => disconnect.mutate({}) },
  };
}
