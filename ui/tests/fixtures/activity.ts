import type { ActivitySummary } from "@/lib/activitySummary";

export const activityFixture: ActivitySummary = {
  id: "ride",
  title: "Morning ride",
  sport: "mountain_bike",
  has_route: false,
  started_at: "2026-11-02T12:00:00Z",
  ended_at: null,
  utc_offset_seconds: null,
  timezone: null,
  location_name: "Asheville",
  location_source: null,
  assisted: null,
  context: { indoor: false, outdoor: true, virtual: false },
  metrics: {
    distance_m: 1609.344,
    elapsed_seconds: 60,
    timer_seconds: null,
    moving_seconds: null,
    ascent_m: 100,
    descent_m: null,
    provenance: {},
    average_heart_rate_bpm: 130,
    max_heart_rate_bpm: 150,
  },
};

export const activityDetailsFixture = {
  ...activityFixture,
  activity_type: "training" as const,
  description: "",
  private_notes: "",
  gear_name: "",
};
