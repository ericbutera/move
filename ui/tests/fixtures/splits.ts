import type { SplitAnalysis } from "@/lib/segmentSplits";
export const splitAnalysisFixture: SplitAnalysis = {
  split_count: 5,
  status: "ready",
  selected_status: "ready",
  effort_count: 2,
  theoretical_seconds: 8,
  calculated_at: "2026-01-05T19:05:00Z",
  selected: {
    id: "effort",
    activity_id: "ride",
    title: "Native ride",
    started_at: "2026-01-05T19:05:00Z",
    duration_seconds: 14,
    available_seconds: 6,
  },
  sections: Array.from({ length: 5 }, (_, index) => ({
    number: index + 1,
    selected_seconds: 3,
    available_seconds: 1,
    selected_speed_mps: 5,
    best: {
      effort_id: "best",
      activity_id: "best-ride",
      title: "Best ride",
      seconds: 2,
      average_speed_mps: 6,
    },
    top: [
      {
        effort_id: "best",
        activity_id: "best-ride",
        title: "Best ride",
        seconds: 2,
        average_speed_mps: 6,
      },
    ],
  })),
};
