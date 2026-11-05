"use client";

import { useUnitSystem } from "@/lib/unitPreferences";
import {
  formatDuration,
  formatSpeed,
  formatCadence,
  formatPower,
  formatCalories,
  formatElevation,
} from "@/lib/activityFormatting";
import type { ActivityLap } from "@/lib/activityAnalysis";

export default function ActivityLapDetails({ lap }: { lap: ActivityLap }) {
  const units = useUnitSystem();
  const measurements = [
    ["Elapsed time", formatDuration(lap.duration_seconds)],
    ["Timer time", formatDuration(lap.timer_seconds)],
    ["Moving time", formatDuration(lap.moving_seconds)],
    ["Elevation gain", formatElevation(lap.ascent_m, units)],
    ["Elevation loss", formatElevation(lap.descent_m, units)],
    ["Max speed", formatSpeed(lap.max_speed_mps, units)],
    ["Avg cadence", formatCadence(lap.average_cadence_rpm)],
    ["Max cadence", formatCadence(lap.max_cadence_rpm)],
    ["Avg power", formatPower(lap.average_power_w)],
    ["Max power", formatPower(lap.max_power_w)],
    ["Calories", formatCalories(lap.energy_j)],
  ];
  return (
    <details>
      <summary className="cursor-pointer whitespace-nowrap">
        {lap.title}
      </summary>
      <dl className="mt-2 grid grid-cols-[auto_auto] gap-x-4 gap-y-1 text-xs">
        {measurements.map(([name, value]) => (
          <div key={name} className="contents">
            <dt className="whitespace-nowrap text-base-content/60">{name}</dt>
            <dd className="whitespace-nowrap text-right tabular-nums">
              {value}
            </dd>
          </div>
        ))}
      </dl>
    </details>
  );
}
