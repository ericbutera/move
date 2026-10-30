import RetryNotice from "../ui/RetryNotice";
import ConnectStrava from "./ConnectStrava";

interface DisconnectedStravaProps {
  available: boolean;
  connecting: boolean;
  disconnecting: boolean;
  retrying: boolean;
  onConnect: () => void;
  onRetry: () => void;
}

export default function DisconnectedStrava({
  available,
  connecting,
  disconnecting,
  retrying,
  onConnect,
  onRetry,
}: DisconnectedStravaProps) {
  if (disconnecting)
    return (
      <RetryNotice
        onRetry={onRetry}
        label="Retry Strava cleanup"
        disabled={retrying || !available}
      >
        Strava access is disabled. Gateway cleanup is still pending.
      </RetryNotice>
    );
  return (
    <ConnectStrava
      available={available}
      pending={connecting}
      onConnect={onConnect}
    />
  );
}
