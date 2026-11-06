import type { Attempt, EffortPoint } from "@/lib/segmentDetail";

export function effortPoint(overrides: Partial<EffortPoint> = {}): EffortPoint {
  return {
    sample_no: 0,
    break_before: false,
    progress: 0,
    elapsed_seconds: 0,
    latitude: 40,
    longitude: -83,
    elevation_m: 100,
    heart_rate_bpm: 100,
    cadence_rpm: 0,
    power_w: 0,
    speed_mps: 4,
    ...overrides,
  };
}

export function effortPoints(): EffortPoint[] {
  return [
    effortPoint({ break_before: true }),
    effortPoint({
      sample_no: 2,
      progress: 0.5,
      elapsed_seconds: 5,
      longitude: -82.5,
      elevation_m: 120,
      heart_rate_bpm: 140,
      cadence_rpm: 80,
      power_w: 200,
      speed_mps: 8,
    }),
    effortPoint({
      sample_no: 4,
      progress: 1,
      elapsed_seconds: 20,
      longitude: -82,
      elevation_m: 140,
      heart_rate_bpm: 160,
      cadence_rpm: 100,
      power_w: 300,
      speed_mps: 12,
    }),
  ];
}

export function effortAttempt(id: string, multiplier = 1): Attempt {
  return {
    id,
    activity_id: id,
    title: id,
    started_at: null,
    duration_seconds: 20 * multiplier,
    distance_m: 100,
    ascent_m: null,
    average_grade_percent: null,
    rank: null,
    award: null,
    earned_personal_rank: null,
    points: effortPoints().map((point) => ({
      ...point,
      elapsed_seconds: point.elapsed_seconds * multiplier,
    })),
  };
}
