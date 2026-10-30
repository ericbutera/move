"use client";

import { useStravaConnection } from "@/lib/useStravaConnection";
import AppCard from "../ui/AppCard";
import CardHeader from "../ui/CardHeader";
import LoadingCard from "../ui/LoadingCard";

export default function StravaConnectionCard() {
  const { status, connect } = useStravaConnection();
  const error = status.error ?? connect.error;
  const { connection, available } = status.data ?? {};
  if (status.isPending) return <LoadingCard />;
  return (
    <AppCard>
      <CardHeader
        title="Strava"
        description="Connect Strava to your Move account."
      />
      {connection ? (
        <p className="mt-4">
          Connected to Strava athlete {connection.athlete_id}.
        </p>
      ) : (
        <button
          className="btn btn-primary mt-4"
          disabled={!available || connect.isPending}
          onClick={() => connect.mutate()}
        >
          {connect.isPending ? "Opening Strava…" : "Connect Strava"}
        </button>
      )}
      {!connection && available === false && (
        <p className="mt-4">Strava connection is not available yet.</p>
      )}
      {error && (
        <p role="alert" className="mt-4">
          {error.message}
        </p>
      )}
    </AppCard>
  );
}
