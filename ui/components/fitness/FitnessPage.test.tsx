import { expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import FitnessPage from "@/app/(authenticated)/fitness/page";
import { fitnessHistory } from "@/tests/fixtures/fitness";
import { expectMarkup } from "@/tests/markup";

vi.mock("@/lib/useFitness", () => ({
  useFitness: () => ({
    range: 6,
    setRange: vi.fn(),
    query: { data: fitnessHistory() },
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
    "All time",
    "Fitness and fatigue history",
    "Form history",
    "Rebuild history",
    "Form zones",
    "Fitness chart legend",
    "High risk",
    "Race ready",
  ]);
  expect(html.match(/class="card bg-base-100 shadow-xl"/g)).toHaveLength(1);
});
