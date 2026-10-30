interface ConnectedStravaProps {
  athleteID: string;
  pending: boolean;
  onDisconnect: () => void;
}

export default function ConnectedStrava({
  athleteID,
  pending,
  onDisconnect,
}: ConnectedStravaProps) {
  return (
    <div className="mt-4">
      <p>Connected to Strava athlete {athleteID}.</p>
      <button
        className="btn btn-outline mt-4"
        disabled={pending}
        onClick={onDisconnect}
      >
        {pending ? "Disconnecting…" : "Disconnect Strava"}
      </button>
    </div>
  );
}
