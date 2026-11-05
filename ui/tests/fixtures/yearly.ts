import type { components } from "@/lib/openapi";
export const yearlyBestFixture: components["schemas"]["YearlyBest"] = {
  year: 2025,
  effort_id: "effort",
  activity_id: "ride",
  title: "Test ride",
  started_at: "2025-01-05T19:05:00Z",
  duration_seconds: 30,
  improvement_previous_seconds: 5,
  improvement_first_seconds: 10,
};
export const yearlyPageFixture: components["schemas"]["SegmentYearlyPage"] = {
  years: [yearlyBestFixture],
  total: 1,
  page: 1,
  per_page: 25,
  calculated_at: "2026-01-01T00:00:00Z",
};
