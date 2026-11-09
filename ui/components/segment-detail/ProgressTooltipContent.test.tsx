import { expect, test } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { progressPointFixture } from "@/tests/fixtures/progress";
import { progressTooltip } from "./progressChartOptions";
import ProgressTooltipContent from "./ProgressTooltipContent";
test("native scatter item tooltips show the percentile even without an axis label", () => {
  const html = renderToStaticMarkup(
    <ProgressTooltipContent
      {...progressTooltip}
      active
      label={undefined}
      payload={[
        {
          graphicalItemId: "effort",
          name: "Time",
          value: 30,
          payload: progressPointFixture,
        },
      ]}
    />,
  );
  expect(html).toContain("Percentile: 50");
  expect(html).toContain("January 5, 2026 7:05pm");
  expect(html).toContain("30s");
  expect(ProgressTooltipContent({ active: false })).toBeNull();
});
