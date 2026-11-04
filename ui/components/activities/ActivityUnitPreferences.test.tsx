import type { ReactNode } from "react";
import { expect, test } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import UnitPreferencesProvider from "../UnitPreferencesProvider";
import ActivityMetricTiles from "./ActivityMetricTiles";
import ActivityLapsTable from "./ActivityLapsTable";
import ActivitySignalTooltip from "./ActivitySignalTooltip";
import { activityFixture } from "@/tests/fixtures/activity";
import { lapFixture } from "@/tests/fixtures/activityAnalysis";
import type { UnitSystem } from "@/lib/activityFormatting";

const cases: [UnitSystem, [string, string, string]][] = [
  ["metric", ["1.6 km", "36.0 km/h", "100 m"]],
  ["imperial", ["1.0 mi", "22.4 mph", "328 ft"]],
  ["mixed", ["1.6 km", "22.4 mph", "100 m"]],
];

test.each(cases)(
  "%s preference reaches list metrics, native laps and chart readings",
  (units, [distance, speed, elevation]) => {
    const tiles = (
      <ActivityMetricTiles
        metrics={{ ...activityFixture.metrics, average_speed_mps: 10 }}
      />
    );
    const laps = (
      <ActivityLapsTable
        laps={[{ ...lapFixture, distance_m: 1609.344, average_speed_mps: 10 }]}
      />
    );
    const tooltip = (
      <ActivitySignalTooltip
        active
        payload={[
          { dataKey: "speed", value: 10 },
          { dataKey: "elevation", value: 100 },
        ]}
      />
    );
    assertUnitText(units, tiles, [distance, speed, elevation]);
    assertUnitText(units, laps, [distance, speed]);
    assertUnitText(units, tooltip, [speed, elevation]);
    expect(activityFixture.metrics.distance_m).toBeCloseTo(1609.344, 6);
  },
);

function assertUnitText(
  units: UnitSystem,
  children: ReactNode,
  expected: string[],
) {
  const html = renderToStaticMarkup(
    <UnitPreferencesProvider units={units}>{children}</UnitPreferencesProvider>,
  );
  for (const value of expected) expect(html).toContain(value);
}
