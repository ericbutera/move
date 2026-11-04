"use client";

import { useStravaConnection } from "@/lib/useStravaConnection";
import AppCard from "../ui/AppCard";
import CardHeader from "../ui/CardHeader";
import ApiErrorMessage from "../ui/ApiErrorMessage";
import LoadingCard from "../ui/LoadingCard";
import ConnectedStrava from "./ConnectedStrava";
import DisconnectedStrava from "./DisconnectedStrava";

export default function StravaConnectionCard() {
  const { status, connect, disconnect } = useStravaConnection();
  const { connection, available } = status.data ?? {};
  if (status.isPending) return <LoadingCard />;
  return (
    <AppCard>
      <CardHeader
        title="Strava"
        description="Connect Strava to your Move account."
      />
      {status.error && <ApiErrorMessage error={status.error} />}
      {connection ? (
        <ConnectedStrava
          athleteID={connection.athlete_id}
          pending={disconnect.isPending}
          onDisconnect={() => disconnect.mutate()}
        />
      ) : (
        <DisconnectedStrava
          available={Boolean(available)}
          connecting={connect.isPending}
          onConnect={() => connect.mutate()}
        />
      )}
    </AppCard>
  );
}
