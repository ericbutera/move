import type { ActivityAnalysis, ChartPoint } from "@/lib/activityAnalysis";

export const emptyActivityAnalysis: ActivityAnalysis = {
  views_ready: false,
  matching_ready: true,
  recording_id: "recording",
  segment_efforts: [],
  climbs: [],
  heart_rate_zones: [],
  chart_points: [],
  laps: [],
};

export const signalPoint: ChartPoint = {
  sample_no: 0,
  progress_part: 0,
  estimated: false,
  elapsed_seconds: 0,
  distance_m: null,
  elevation_m: 100,
  speed_mps: 0,
  heart_rate_bpm: 120,
  cadence_rpm: null,
  power_w: 0,
  break: false,
};
