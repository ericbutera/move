interface ConnectStravaProps {
  available: boolean;
  pending: boolean;
  onConnect: () => void;
}

export default function ConnectStrava({
  available,
  pending,
  onConnect,
}: ConnectStravaProps) {
  return (
    <div className="mt-4">
      <button
        className="btn btn-primary"
        disabled={!available || pending}
        onClick={onConnect}
      >
        {pending ? "Opening Strava…" : "Connect Strava"}
      </button>
      {!available && (
        <p className="mt-4">Strava connection is not available yet.</p>
      )}
    </div>
  );
}
