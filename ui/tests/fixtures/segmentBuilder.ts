import type { BuilderSource } from "@/lib/segmentBuilder";
export function builderFixture(): BuilderSource {
  return {
    activity_id: "11111111-1111-4111-8111-111111111111",
    recording_id: "22222222-2222-4222-8222-222222222222",
    recording_sha256: "a".repeat(64),
    title: "Test ride",
    status: "ready",
    page: 1,
    total_parts: 2,
    part_no: 3,
    point_count: 3,
    points: [0, 1, 2].map((index) => ({
      sample_no: index * 3,
      latitude: 45 + index / 1000,
      longitude: -85,
      elevation_m: index === 1 ? null : 0,
      distance_meters: index * 100,
      progress_part: 0,
      distance_estimated: false,
      recorded_at:
        "2026-11-01T12:00:" + String(index * 10).padStart(2, "0") + "Z",
    })),
  };
}
