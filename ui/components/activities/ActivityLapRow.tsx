"use client";

import { useUnitSystem } from "@/lib/unitPreferences";

import {
  formatDistance,
  formatDuration,
  formatHeartRate,
  formatSpeed,
  formatCadence,
  formatPower,
  formatCalories,
} from "@/lib/activityFormatting";
import type { ActivityLap } from "@/lib/activityAnalysis";

export default function ActivityLapRow({ lap }: { lap: ActivityLap }) {
  const units = useUnitSystem();
  const measurements = [
    ["elapsed", formatDuration(lap.duration_seconds)],
    ["timer", formatDuration(lap.timer_seconds)],
    ["distance", formatDistance(lap.distance_m, units)],
    ["average-speed", formatSpeed(lap.average_speed_mps, units)],
    ["max-speed", formatSpeed(lap.max_speed_mps, units)],
    ["average-heart-rate", formatHeartRate(lap.average_heart_rate_bpm)],
    ["max-heart-rate", formatHeartRate(lap.max_heart_rate_bpm)],
    ["average-cadence", formatCadence(lap.average_cadence_rpm)],
    ["max-cadence", formatCadence(lap.max_cadence_rpm)],
    ["average-power", formatPower(lap.average_power_w)],
    ["max-power", formatPower(lap.max_power_w)],
    ["calories", formatCalories(lap.energy_j)],
  ];
  return (
    <tr>
      <th scope="row">{lap.lap_index + 1}</th>
      <td>{lap.title}</td>
      {measurements.map(([name, value]) => (
        <td key={name} className="whitespace-nowrap tabular-nums">
          {value}
        </td>
      ))}
    </tr>
  );
}
