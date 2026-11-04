import type {
  ActivityAnalysis,
  ActivityLap,
  ChartPoint,
} from "@/lib/activityAnalysis";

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

export const lapFixture: ActivityLap = {
  lap_index: 0,
  title: "Warm up",
  duration_seconds: 60,
  timer_seconds: 50,
  distance_m: 1609.344,
  average_speed_mps: null,
  max_speed_mps: null,
  average_heart_rate_bpm: 130,
  max_heart_rate_bpm: null,
  average_cadence_rpm: 80,
  max_cadence_rpm: 90,
  average_power_w: 0,
  max_power_w: 200,
  energy_j: 41840,
};
