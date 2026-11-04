import {
  DEFAULT_UNIT_SYSTEM,
  type UnitSystem,
  formatElevation,
  formatHeartRate,
  formatPower,
  formatSpeed,
} from "./activityFormatting";
import type { ChartPoint } from "./activityAnalysis";

export type SignalKey = "heartRate" | "power" | "speed" | "elevation";
export type SignalSeries = {
  key: SignalKey;
  label: string;
  field: "heart_rate_bpm" | "power_w" | "speed_mps" | "elevation_m";
  color: string;
  dotClass: string;
  summary: string;
};
const metrics = [
  {
    key: "heartRate",
    field: "heart_rate_bpm",
    label: "Heart rate",
    color: "var(--color-error)",
    dotClass: "bg-error",
    prefix: "Shown peak",
  },
  {
    key: "power",
    field: "power_w",
    label: "Power",
    color: "var(--color-warning)",
    dotClass: "bg-warning",
    prefix: "Shown peak",
  },
  {
    key: "speed",
    field: "speed_mps",
    label: "Speed",
    color: "var(--color-info)",
    dotClass: "bg-info",
    prefix: "Shown top speed",
  },
  {
    key: "elevation",
    field: "elevation_m",
    label: "Elevation",
    color: "var(--color-success)",
    dotClass: "bg-success",
    prefix: "",
  },
] as const;

export function signalSeries(
  points: ChartPoint[],
  units: UnitSystem = DEFAULT_UNIT_SYSTEM,
): SignalSeries[] {
  return metrics.flatMap((metric) => {
    const values = points.flatMap((point) => {
      const value = point[metric.field];
      return value == null || !Number.isFinite(value) ? [] : [value];
    });
    if (values.length < 2) return [];
    const range = values.reduce(
      (current, value) => ({
        min: Math.min(current.min, value),
        max: Math.max(current.max, value),
      }),
      { min: Infinity, max: -Infinity },
    );
    const summary =
      metric.key === "elevation"
        ? `${signalValue(metric.key, range.min, units)} to ${signalValue(metric.key, range.max, units)}`
        : `${metric.prefix} ${signalValue(metric.key, range.max, units)}`;
    return [{ ...metric, summary }];
  });
}

export function signalRows(points: ChartPoint[]) {
  return points.flatMap((point) => {
    const row = {
      elapsedSeconds: point.elapsed_seconds,
      heartRate: point.heart_rate_bpm,
      power: point.power_w,
      speed: point.speed_mps,
      elevation: point.elevation_m,
    };
    if (!point.break) return [row];
    return [
      {
        elapsedSeconds: point.elapsed_seconds,
        heartRate: null,
        power: null,
        speed: null,
        elevation: null,
      },
      row,
    ];
  });
}

export function elapsedAxisLabel(value: number) {
  if (value <= 0) return "0m";
  const hours = Math.floor(value / 3600);
  const minutes = Math.floor((value % 3600) / 60);
  if (hours > 0) return minutes > 0 ? `${hours}h ${minutes}m` : `${hours}h`;
  return minutes > 0 ? `${minutes}m` : `${value}s`;
}

export function signalValue(
  key: string,
  value: number | undefined,
  units: UnitSystem = DEFAULT_UNIT_SYSTEM,
) {
  switch (key) {
    case "speed":
      return formatSpeed(value, units);
    case "elevation":
      return formatElevation(value, units);
    case "heartRate":
      return formatHeartRate(value);
    case "power":
      return formatPower(value);
    default:
      return "--";
  }
}

export function signalLineStyle(series: SignalSeries) {
  const elevation = series.key === "elevation";
  return {
    type: "linear" as const,
    dataKey: series.key,
    yAxisId: series.key,
    stroke: series.color,
    strokeWidth: elevation ? 1.75 : 2,
    strokeOpacity: elevation ? 0.35 : 1,
    fill: series.color,
    fillOpacity: elevation ? 0.08 : 0,
    dot: false as const,
    connectNulls: false,
    isAnimationActive: false,
  };
}
