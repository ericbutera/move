import type { components } from "./openapi";
import type { OverlayKind } from "./activityMapSelection";
import { segmentColors } from "./activitySegments";
export type MapOverlay = components["schemas"]["ActivityMapOverlay"];
export type MapLayer = components["schemas"]["ActivityMapLayer"];
export type OverlayState = {
  kind: OverlayKind;
  layer: MapLayer;
  visible: boolean;
  selected: string[];
  hovered: string | null;
};
export function overlayColor(index: number) {
  return segmentColors[index % segmentColors.length];
}
export function overlayFeatures(layers: OverlayState[]) {
  return {
    type: "FeatureCollection" as const,
    features: layers
      .flatMap((layer) =>
        layer.visible
          ? layer.layer.overlays.flatMap((overlay, index) => {
              const properties = overlayProperties(layer, overlay.id, index);
              return overlay.parts.map((part) => ({
                type: "Feature" as const,
                properties,
                geometry: {
                  type: "LineString" as const,
                  coordinates: part.points.map((point) => [
                    point.longitude,
                    point.latitude,
                  ]),
                },
              }));
            })
          : [],
      )
      .sort(
        (a, b) => Number(a.properties.focused) - Number(b.properties.focused),
      ),
  };
}

function overlayProperties(layer: OverlayState, id: string, index: number) {
  const focused = layer.hovered === id || layer.selected.includes(id);
  const dimmed =
    !focused && (layer.hovered !== null || layer.selected.length > 0);
  const color = layer.kind === "climbs" ? "#f97316" : overlayColor(index);
  return { id, kind: layer.kind, focused, color: dimmed ? "#0060df" : color };
}
