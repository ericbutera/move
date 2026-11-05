import { expect, test } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import ActivityLapsTable from "./ActivityLapsTable";
import { lapFixture } from "@/tests/fixtures/activityAnalysis";

test("timer-only laps keep elapsed missing and preserve zero and native measurements", () => {
  const html = renderToStaticMarkup(
    <ActivityLapsTable laps={[{ ...lapFixture, duration_seconds: null }]} />,
  );
  for (const value of [
    "Elapsed time",
    "Timer time",
    "50s",
    "--",
    "80 rpm",
    "90 rpm",
    "0 W",
    "200 W",
    "10 kcal",
  ])
    expect(html).toContain(value);
  expect(html).not.toContain("60s");
});

test("laps retain Bike's seven primary columns with native details under the name", () => {
  const html = renderToStaticMarkup(<ActivityLapsTable laps={[lapFixture]} />);
  expect(html.match(/scope="col"/g)).toHaveLength(7);
  expect(html).toContain("table table-sm table-zebra");
  expect(html).toContain("<details>");
  expect(html).toContain("Time excludes pauses");
  expect(html).toContain("Elevation gain");
});
