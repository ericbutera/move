import { expect, test } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import ActivityClimbsTable from "./ActivityClimbsTable";
import ActivitySegmentsTable from "./ActivitySegmentsTable";
import ActivityLapsCard from "./ActivityLapsCard";
import ActivityZoneDistribution from "./ActivityZoneDistribution";
import ActivitySignalsCard from "./ActivitySignalsCard";
import { signalPoint } from "@/tests/fixtures/activityAnalysis";

const populatedCards = (
  <>
    <ActivitySegmentsTable
      efforts={[
        {
          id: "effort",
          segment_id: "segment",
          title: "Test hill",
          duration_seconds: 60,
          distance_m: 1609.344,
          ascent_m: 100,
          average_grade_percent: 6,
          overall_rank: 2,
          personal_rank: 1,
          first_sample: 0,
          last_sample: 10,
        },
      ]}
    />
    <ActivityClimbsTable
      climbs={[
        {
          id: "climb",
          distance_m: 1000,
          ascent_m: 80,
          average_grade_percent: 8,
          duration_seconds: null,
          category: null,
          start_distance_m: 0,
          end_distance_m: 1000,
        },
      ]}
    />
    <ActivityLapsCard
      laps={[
        {
          lap_index: 0,
          title: "Warm up",
          duration_seconds: 60,
          distance_m: 1609.344,
          average_speed_mps: null,
          average_heart_rate_bpm: 130,
          max_heart_rate_bpm: null,
        },
      ]}
    />
    <ActivityZoneDistribution
      zones={[
        {
          zone: 2,
          label: "Z2",
          min_bpm: 120,
          max_bpm: 140,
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
    "#2",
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
