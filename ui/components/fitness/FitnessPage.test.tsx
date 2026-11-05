import { expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import FitnessPage from "@/app/(authenticated)/fitness/page";
import { fitnessPoints } from "@/tests/fixtures/fitness";
import { expectMarkup } from "@/tests/markup";

vi.mock("@/lib/useFitness", () => ({
  useFitness: () => ({
    months: 6,
    setMonths: vi.fn(),
    query: { data: { points: fitnessPoints(), through_day: "2026-11-10" } },
    rebuild: { isPending: false, mutate: vi.fn() },
  }),
}));

test("fitness keeps saved summaries, date controls and plots within Bike's bounded card", () => {
  const html = renderToStaticMarkup(<FitnessPage />);
  expectMarkup(html, [
    "max-w-6xl",
    "px-4 py-8 sm:px-6 lg:px-8",
    "Training load",
    "Current fitness",
    "12.0",
    "Fitness date range",
    "Fitness and fatigue history",
    "Form history",
    "Rebuild history",
  ]);
  expect(html.match(/class="card bg-base-100 shadow-xl"/g)).toHaveLength(1);
});
