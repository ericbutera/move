import type { MapLayer } from "./activityMapOverlays";
import type { useActivityEffort } from "./useActivityEffort";
export function selectedEffortLayer(
  layer: MapLayer,
  effort: ReturnType<typeof useActivityEffort>,
  id: string | null,
): MapLayer {
  if (!effort.selected || !effort.overlay.parts.length) return layer;
  return {
    ...layer,
    overlays: layer.overlays.map((overlay) =>
      overlay.id === id ? { ...overlay, parts: effort.overlay.parts } : overlay,
    ),
  };
}
