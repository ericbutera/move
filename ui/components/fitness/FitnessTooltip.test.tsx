import { expect, test } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { fitnessPoints } from "@/tests/fixtures/fitness";
import { expectMarkup } from "@/tests/markup";
import FitnessTooltip from "./FitnessTooltip";
test("fitness tooltips share friendly dates and one-decimal saved measurements", () => {
  const html = renderToStaticMarkup(
    <FitnessTooltip active payload={[{ payload: fitnessPoints()[0] }]} />,
  );
  expectMarkup(html, [
    "November 1, 2026",
    "Training load",
    "10.0",
    "Fitness",
    "12.0",
    "Fatigue",
    "15.0",
    "Form",
    "-3.0",
  ]);

  expect(html.match(/<dt>/g)).toHaveLength(4);
});
test("form tooltips show form only and inactive tooltips stay hidden", () => {
  const payload = [{ payload: fitnessPoints()[0] }];
  const html = renderToStaticMarkup(
    <FitnessTooltip active payload={payload} form />,
  );
  expect(html).toContain("-3.0");
  expect(html).not.toContain("Training load");
  expect(renderToStaticMarkup(<FitnessTooltip payload={payload} />)).toBe("");
});
