import type { FitnessHistoryData } from "@/lib/fitnessSummary";
import type { FitnessDay } from "@/lib/fitness";

export function fitnessPoints(): FitnessDay[] {
  return Array.from({ length: 10 }, (_, index) => ({
    date: `2026-11-${String(index + 1).padStart(2, "0")}`,
    training_load: 10,
    activity_count: 1,
    estimated_count: 0,
    fitness: 12,
    fatigue: 15,
    form: -3,
  }));
}

export function fitnessHistory(): FitnessHistoryData {
  return {
    points: fitnessPoints(),
    pending: false,
    through_day: "2026-11-10",
    fitness_window_days: 42,
    fatigue_window_days: 7,
  };
}
