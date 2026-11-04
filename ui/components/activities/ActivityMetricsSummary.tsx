"use client";

import { useUnitSystem } from "@/lib/unitPreferences";

import AppCard from "../ui/AppCard";
import type { ActivitySummary } from "@/lib/activitySummary";
import {
  formatDistance,
  formatDuration,
  formatElevation,
} from "@/lib/activityFormatting";

export default function ActivityMetricsSummary({
  activity,
}: {
  activity: ActivitySummary;
}) {
  const units = useUnitSystem();
  const metrics = activity.metrics;
  const values = [
    { label: "Distance", value: formatDistance(metrics.distance_m, units) },
    {
      label: "Moving time",
      value: formatDuration(metrics.moving_seconds),
    },
    { label: "Elevation", value: formatElevation(metrics.ascent_m, units) },
  ];
  return (
    <AppCard as="section" aria-label="Activity summary">
      <div className="grid gap-x-6 gap-y-4 sm:grid-cols-2 xl:grid-cols-4">
        {values.map(({ label, value }) => (
          <div key={label} className="min-w-0">
            <div className="truncate text-3xl font-semibold text-base-content sm:text-4xl">
              {value}
            </div>
            <div className="mt-1 text-sm text-base-content/60">{label}</div>
          </div>
        ))}
        {/* Relative effort awaits Move training calculations. */}
      </div>
    </AppCard>
  );
}
