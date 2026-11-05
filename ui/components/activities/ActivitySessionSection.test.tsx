import { expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import ActivitySessionSection from "./ActivitySessionSection";
import { emptyActivityAnalysis } from "@/tests/fixtures/activityAnalysis";
import { activityFixture } from "@/tests/fixtures/activity";

test("saved session pages show leg metrics and the full count", () => {
  const data = {
    ...emptyActivityAnalysis,
    session_count: 27,
    sessions: [
      {
        session_index: 25,
        sport: "run",
        started_at: null,
        ended_at: null,
        bounds_conflict: true,
        metrics: activityFixture.metrics,
      },
    ],
  };
  const html = renderToStaticMarkup(
    <ActivitySessionSection data={data} page={2} onPageChange={vi.fn()} />,
  );
  expect(html).toContain("27 sessions");
  expect(html).toContain("Session 26");
  expect(html).toContain("Run");
  expect(html).toContain("Some observations fall outside");
});

test("ordinary single-session activities keep their existing card layout", () => {
  expect(
    renderToStaticMarkup(
      <ActivitySessionSection
        data={{ ...emptyActivityAnalysis, session_count: 1 }}
        page={1}
        onPageChange={vi.fn()}
      />,
    ),
  ).toBe("");
});
