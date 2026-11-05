import { expect, test } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import ActivityZoneSummary from "./ActivityZoneSummary";
import { heartRateZoneRange } from "@/lib/heartRateZones";

test("zones explain applied settings and their measured-time denominator", () => {
  const html = renderToStaticMarkup(
    <ActivityZoneSummary
      summary={{
        effective_date: "2020-01-01",
        ceilings_bpm: [120, 140, 160, 180],
        classified_seconds: 600,
        unclassified_seconds: 120,
      }}
    />,
  );
  for (const text of [
    "January 1, 2020",
    "120 / 140 / 160 / 180",
    "unclassified",
    "not moving or timer time",
  ])
    expect(html).toContain(text);
  expect(
    heartRateZoneRange({
      zone: 2,
      label: "Z2",
      lower_exclusive_bpm: 120,
      upper_inclusive_bpm: 140,
      duration_seconds: 600,
      share_percent: 100,
    }),
  ).toBe("Above 120 bpm to 140 bpm");
});

test("missing thresholds link to configuration without showing fabricated zone time", () => {
  const html = renderToStaticMarkup(
    <ActivityZoneSummary
      summary={{
        effective_date: null,
        ceilings_bpm: [],
        classified_seconds: 0,
        unclassified_seconds: 600,
      }}
    />,
  );
  expect(html).toContain('href="/account"');
  expect(html).toContain("No thresholds apply");
});
