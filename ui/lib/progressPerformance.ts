import type { progressPlotPoints } from "./segmentProgress";
export type PlotPoint = ReturnType<typeof progressPlotPoints>[number];
export type BackgroundPoint = { x: number; y: number; color: string };
export type BackgroundAxes = {
  x: (value: number) => number | undefined;
  y: (value: number) => number | undefined;
  plot: { x: number; y: number; width: number; height: number };
};
const COLORS = ["#dc2626", "#ea580c", "#d97706", "#0d9488", "#16a34a"];
export function performanceColor(percentile: number | null) {
  if (percentile === null || !Number.isFinite(percentile)) return "#64748b";
  return COLORS[Math.max(0, Math.min(4, Math.floor(percentile / 20)))];
}
export function backgroundPoints(data: PlotPoint[], axes: BackgroundAxes) {
  if (axes.plot.width <= 0) return [];
  const points = data.flatMap((point): BackgroundPoint[] => {
    if (point.background_seconds === null) return [];
    const x = axes.x(point.position),
      y = axes.y(point.background_seconds);
    if (
      typeof x !== "number" ||
      typeof y !== "number" ||
      !Number.isFinite(x + y)
    )
      return [];
    return [{ x, y, color: performanceColor(point.background_percentile) }];
  });
  if (points.length !== 1) return points;
  return [
    { ...points[0], x: axes.plot.x },
    { ...points[0], x: axes.plot.x + axes.plot.width },
  ];
}
