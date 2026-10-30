"use client";

import { useStravaConnection } from "@/lib/useStravaConnection";
import AppCard from "../ui/AppCard";
import CardHeader from "../ui/CardHeader";
import LoadingCard from "../ui/LoadingCard";
import ConnectedStrava from "./ConnectedStrava";
import DisconnectedStrava from "./DisconnectedStrava";

export default function StravaConnectionCard() {
  const { status, connect, disconnect } = useStravaConnection();
  const error = status.error ?? connect.error ?? disconnect.error;
  const { connection, available, disconnecting } = status.data ?? {};
  if (status.isPending) return <LoadingCard />;
  return (
    <AppCard>
      <CardHeader
        title="Strava"
        description="Connect Strava to your Move account."
      />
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
          disconnecting={Boolean(disconnecting)}
          retrying={disconnect.isPending}
          onRetry={() => disconnect.mutate()}
          onConnect={() => connect.mutate()}
        />
      )}
      {error && (
        <p role="alert" className="mt-4">
          {error.message}
        </p>
      )}
    </AppCard>
  );
}
