import type { ProgressPage, ProgressPoint } from "@/lib/segmentProgress";
import type { useSegmentProgress } from "@/lib/useSegmentProgress";
export const progressPointFixture: ProgressPoint = {
  percentile: 50,
  daily_best_seconds: 25,
  daily_best_percentile: 90,
  period: "2026-01-01",
  effort_id: "effort",
  activity_id: "ride",
  title: "Test ride",
  started_at: "2026-01-05T19:05:00Z",
  duration_seconds: 30,
  improvement_previous_seconds: 5,
  improvement_first_seconds: 10,
};
export const progressPageFixture: ProgressPage = {
  context_calculated_at: "2026-11-08T12:00:00Z",
  points: [progressPointFixture],
  range: "all",
  grain: "year",
  date: "2026-11-08",
  from: "",
  through: "",
  previous_date: "",
  next_date: "",
  total: 1,
  page: 1,
  per_page: 25,
  calculated_at: "2026-11-08T12:00:00Z",
};
export function progressState(
  data: ProgressPage | undefined = progressPageFixture,
) {
  return {
    data,
    points: data?.points ?? [],
    visible: data?.points ?? [],
    page: 1,
    date: "2026-11-08",
    range: data?.range ?? "all",
    navigate: () => undefined,
    query: {
      isPending: !data,
      isError: false,
      isFetching: false,
      isPlaceholderData: false,
    },
  } as unknown as ReturnType<typeof useSegmentProgress>;
}
