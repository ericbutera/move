import type { SegmentGroups, SegmentRuns } from "@/lib/activitySegments";
import { segmentEffortFixture } from "./activityAnalysis";
export const activitySegmentsFixture: SegmentGroups = {
  recording_id: "recording",
  recording_sha256: "a".repeat(64),
  status: "ready",
  page: 1,
  per_page: 25,
  total: 1,
  groups: [
    {
      segment_id: "segment",
      title: "Test hill",
      starred: true,
      effort_count: 26,
      best_effort_id: "last-effort",
      best_duration_seconds: 30,
      personal_rank: 1,
      award: "personal-best",
      earned_personal_rank: 1,
      peak_heart_rate_bpm: 180,
      trend: "faster",
    },
  ],
};
export const activityRunsFixture: SegmentRuns = {
  recording_id: "recording",
  recording_sha256: "a".repeat(64),
  status: "ready",
  page: 2,
  per_page: 25,
  total: 26,
  efforts: [
    { ...segmentEffortFixture, id: "last-effort", duration_seconds: 30 },
  ],
};
