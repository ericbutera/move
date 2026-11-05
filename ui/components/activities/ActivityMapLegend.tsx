import { overlayColor, type OverlayState } from "@/lib/activityMapOverlays";
import type { OverlayKind } from "@/lib/activityMapSelection";
import ActivityMapLegendItem from "./ActivityMapLegendItem";
export default function ActivityMapLegend({
  layer,
  toggle,
  hover,
}: {
  layer: OverlayState;
  toggle: (kind: OverlayKind, id: string) => void;
  hover: (id: string | null) => void;
}) {
  if (!layer.visible) return null;
  return (
    <div
      className="card-actions mt-4 gap-2"
      role="group"
      aria-label={layer.kind === "segments" ? "Map segments" : "Map climbs"}
    >
      {layer.layer.overlays.map((overlay, index) => (
        <ActivityMapLegendItem
          key={overlay.id}
          overlay={overlay}
          selected={layer.selected.includes(overlay.id)}
          color={layer.kind === "segments" ? overlayColor(index) : "#f97316"}
          showCount={layer.kind === "segments"}
          toggle={() => toggle(layer.kind, overlay.id)}
          hover={hover}
        />
      ))}
    </div>
  );
}
