import { expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import ActivityClimbsTable from "./ActivityClimbsTable";
import ActivitySegmentsTable from "./ActivitySegmentsTable";
import ActivityLapsCard from "./ActivityLapsCard";
import ActivityZoneDistribution from "./ActivityZoneDistribution";
import ActivitySignalsCard from "./ActivitySignalsCard";
import {
  climbFixture,
  signalPoint,
  lapFixture,
} from "@/tests/fixtures/activityAnalysis";

import { activitySegmentsFixture } from "@/tests/fixtures/activitySegments";
vi.mock("../segments/SegmentStar", () => ({ default: () => null }));
const populatedCards = (
  <>
    <ActivitySegmentsTable id="ride" data={activitySegmentsFixture} />
    <ActivityClimbsTable climbs={[climbFixture]} />
    <ActivityLapsCard laps={[lapFixture]} />
    <ActivityZoneDistribution
      zones={[
        {
          zone: 2,
          label: "Z2",
          lower_exclusive_bpm: 120,
          upper_inclusive_bpm: 140,
          duration_seconds: 60,
          share_percent: 50,
        },
      ]}
    />
    <ActivitySignalsCard
      points={[
        signalPoint,
        { ...signalPoint, elapsed_seconds: 60, heart_rate_bpm: 150 },
      ]}
    />
  </>
);

test("synthetic populated cards retain Bike's units, nullable readings, tables and zone bars", () => {
  const html = renderToStaticMarkup(populatedCards);
  for (const text of [
    "Test hill",
    "26",
    "Climb 1",
    "8.0%",
    "Warm up",
    "130 bpm",
    "1.0 mi",
    "Z2",
    "50%",
    "width:50%",
    "Ride signals",
    "Shown peak 150 bpm",
  ])
    expect(html).toContain(text);
  expect(html).toContain('<th scope="row">1</th>');
});

vi.mock("./ActivitySegmentRuns", () => ({ default: () => null }));
