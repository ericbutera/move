import { test } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import ActivityMetricsSummary from "./ActivityMetricsSummary";
import { activityDetailsFixture } from "@/tests/fixtures/activity";
import { expectMarkup } from "@/tests/markup";

test.each([
  {
    value: 56.25,
    method: "heart-rate-zones",
    points: ">56<",
    explanation: "configured heart-rate zones",
  },
  {
    value: 56.25,
    method: "heart-rate-ratio",
    points: ">56<",
    explanation: "recorded average and maximum",
  },
  {
    value: 0,
    method: "heart-rate-default-maximum",
    points: ">0<",
    explanation: "default maximum",
  },
  {
    value: 36,
    method: "duration-assumption",
    points: ">36<",
    explanation: "assumed intensity",
  },
  {
    value: undefined,
    method: undefined,
    points: ">--<",
    explanation: "No estimate is available",
  },
])(
  "relative effort displays saved $value with $method provenance",
  ({ value, method, points, explanation }) => {
    const activity = {
      ...activityDetailsFixture,
      relative_effort: value,
      relative_effort_method: method,
    };
    const html = renderToStaticMarkup(
      <ActivityMetricsSummary activity={activity} />,
    );
    expectMarkup(html, [
      "Relative effort",
      'data-icon="circle-question"',
      points,
      explanation,
      "xl:grid-cols-4",
    ]);
  },
);
