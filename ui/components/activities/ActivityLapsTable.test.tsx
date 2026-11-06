import { expect, test } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import ActivityLapsTable from "./ActivityLapsTable";
import ActivityLapDetails from "./ActivityLapDetails";
import { lapFixture } from "@/tests/fixtures/activityAnalysis";

test("timer-only lap details keep elapsed missing and preserve zero and native measurements", () => {
  const html = renderToStaticMarkup(
    <ActivityLapDetails lap={{ ...lapFixture, duration_seconds: null }} />,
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

test("laps retain Bike's seven primary columns and plain names with separate Details buttons", () => {
  const html = renderToStaticMarkup(<ActivityLapsTable laps={[lapFixture]} />);
  expect(html.match(/scope="col"/g)).toHaveLength(7);
  expect(html).toContain("table table-sm table-zebra");
  expect(html).toContain("Warm up");
  expect(html).toContain(">Details</button>");
  expect(html).toContain("Time excludes pauses");
  expect(html).not.toContain("<details");
  expect(html).not.toContain("<summary");
  expect(html).not.toContain("<dialog");
  expect(html).not.toContain("Elevation gain");
});
