import { expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { progressPointFixture } from "@/tests/fixtures/progress";
import ProgressPerformanceDot from "./ProgressPerformanceDot";
test("dots use their own percentile and remain independent of background performance", () => {
  const html = renderToStaticMarkup(
    <svg>
      <ProgressPerformanceDot cx={10} cy={20} payload={progressPointFixture} />
    </svg>,
  );
  expect(html).toContain('fill="#d97706"');
  expect(html).not.toContain('fill="#16a34a"');
  expect(ProgressPerformanceDot({})).toBeNull();
});
test("the colored dot preserves the chart's native pointer handlers", () => {
  const onMouseEnter = vi.fn();
  const dot = ProgressPerformanceDot({
    cx: 10,
    cy: 20,
    payload: progressPointFixture,
    onMouseEnter,
  });
  expect(dot?.props.onMouseEnter).toBe(onMouseEnter);
  expect(dot?.props.pointerEvents).toBe("all");
  expect(dot?.props["data-effort-id"]).toBe("effort");
});
