import type { components } from "./openapi";
import type { SegmentPoint } from "./segmentDetail";
import { profilePointAt } from "./segmentProfile";
import { overlayColor } from "./activityMapOverlays";
export type SplitAnalysis = components["schemas"]["SegmentSplits"];
export type SplitSection = components["schemas"]["SegmentSplitSection"];
export const SPLIT_COUNTS = [5, 10, 20] as const;
export type SplitCount = (typeof SPLIT_COUNTS)[number];
export function splitSeconds(seconds?: number | null) {
  return seconds == null ? "--" : seconds.toFixed(1) + "s";
}
export function splitLabel(section: number, count: number) {
  return ((section - 1) * 100) / count + "–" + (section * 100) / count + "%";
}
export function splitChartSection(state: {
  activeTooltipIndex?: string | number | null;
}) {
  return state.activeTooltipIndex == null
    ? null
    : Number(state.activeTooltipIndex) + 1;
}
export function splitRoute(
  points: SegmentPoint[],
  count: number,
  section: number,
) {
  const length = points.at(-1)?.distance_meters ?? 0;
  if (!length || points.length < 2) return [];
  const start = ((section - 1) * length) / count,
    end = (section * length) / count;
  const first = profilePointAt(points, start),
    last = profilePointAt(points, end);
  if (!first || !last) return [];
  return [
    first,
    ...points.filter(
      (point) => point.distance_meters > start && point.distance_meters < end,
    ),
    last,
  ];
}
export function splitFeatures(
  points: SegmentPoint[],
  count: number,
  active: number,
) {
  return {
    type: "FeatureCollection" as const,
    features: Array.from({ length: count }, (_, index) => ({
      type: "Feature" as const,
      properties: {
        id: String(index + 1),
        kind: "segments" as const,
        focused: index + 1 === active,
        color: index + 1 === active ? "#f97316" : overlayColor(index),
      },
      geometry: {
        type: "LineString" as const,
        coordinates: splitRoute(points, count, index + 1).map((point) => [
          point.longitude,
          point.latitude,
        ]),
      },
    })).filter((feature) => feature.geometry.coordinates.length >= 2),
  };
}

export type SplitControls = {
  active: number;
  hover: (section: number | null) => void;
  select: (section: number) => void;
};
