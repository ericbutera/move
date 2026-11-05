import type {
  ActivityAnalysis,
  ActivityLap,
  ChartPoint,
  SegmentEffort,
} from "@/lib/activityAnalysis";

export const emptyActivityAnalysis: ActivityAnalysis = {
  climb_count: 0,
  status: {
    signals: "empty",
    segments: "empty",
    effort_views: "empty",
    laps: "empty",
    climbs: "unavailable",
    heart_rate_zones: "unavailable",
  },
  recording_sha256: "a".repeat(64),
  recording_id: "recording",
  segment_efforts: [],
  climbs: [],
  heart_rate_zones: [],
  chart_points: [],
  laps: [],
  sessions: [],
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
  moving_seconds: null,
  ascent_m: 10,
  descent_m: 8,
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

export const segmentEffortFixture: SegmentEffort = {
  id: "effort",
  segment_id: "segment",
  title: "Test hill",
  playback_status: "ready",
  duration_seconds: 60,
  distance_m: 1609.344,
  ascent_m: 100,
  average_grade_percent: 6,
  overall_rank: 2,
  personal_rank: 1,
  max_heart_rate_bpm: 175,
  award: "personal-best",
  first_sample: 0,
  last_sample: 10,
};

export const climbFixture: ActivityAnalysis["climbs"][number] = {
  id: "climb",
  activity_id: "activity",
  sequence: 1,
  first_sample: 0,
  last_sample: 3,
  progress_part: 0,
  gain_m: 80,
  distance_m: 1000,
  ascent_m: 80,
  average_grade_percent: 8,
  duration_seconds: 300,
  category: null,
  start_distance_m: 0,
  end_distance_m: 1000,
};
