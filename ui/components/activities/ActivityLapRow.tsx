"use client";

import { useUnitSystem } from "@/lib/unitPreferences";
import {
  formatDistance,
  formatDuration,
  formatHeartRate,
  formatSpeed,
} from "@/lib/activityFormatting";
import type { ActivityLap } from "@/lib/activityAnalysis";
import ActivityLapDetailsButton from "./ActivityLapDetailsButton";

export default function ActivityLapRow({ lap }: { lap: ActivityLap }) {
  const units = useUnitSystem();
  const measurements = [
    ["timer", formatDuration(lap.timer_seconds)],
    ["distance", formatDistance(lap.distance_m, units)],
    ["average-speed", formatSpeed(lap.average_speed_mps, units)],
    ["average-heart-rate", formatHeartRate(lap.average_heart_rate_bpm)],
    ["max-heart-rate", formatHeartRate(lap.max_heart_rate_bpm)],
  ];
  return (
    <tr>
      <th scope="row">{lap.lap_index + 1}</th>
      <td>
        <div className="flex items-center gap-2">
          <span>{lap.title}</span>
          <ActivityLapDetailsButton lap={lap} />
        </div>
      </td>
      {measurements.map(([name, value]) => (
        <td key={name} className="whitespace-nowrap tabular-nums">
          {value}
        </td>
      ))}
    </tr>
  );
}
