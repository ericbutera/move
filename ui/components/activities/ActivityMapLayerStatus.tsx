import type { MapLayer } from "@/lib/activityMapOverlays";
export default function ActivityMapLayerStatus({
  layer,
  label,
}: {
  layer: MapLayer;
  label: string;
}) {
  if (layer.status === "ready" || layer.status === "empty") return null;
  let message = label + " are unavailable for this activity.";
  if (layer.status === "pending")
    message = "Preparing " + label.toLowerCase() + "…";
  if (layer.status === "failed")
    message =
      label + " could not be prepared. Rebuild the activity analysis to retry.";
  if (layer.unavailable_reason)
    message =
      label +
      " are too detailed to display together. Individual results remain available below.";
  return (
    <p className="mt-3 text-sm text-base-content/70" role="status">
      {message}
    </p>
  );
}
