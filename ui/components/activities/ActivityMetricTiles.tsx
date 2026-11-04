"use client";

import { useUnitSystem } from "@/lib/unitPreferences";

import { activityTiles } from "@/lib/activityPresentation";
import type { ActivitySummary } from "@/lib/activitySummary";

export default function ActivityMetricTiles({
  metrics,
}: {
  metrics: ActivitySummary["metrics"];
}) {
  const units = useUnitSystem();
  return (
    <div className="mt-3 grid gap-2 sm:grid-cols-2 xl:grid-cols-5">
      {activityTiles(metrics, units).map(({ label, value }) => (
        <div
          key={label}
          className="stats border border-base-300 bg-base-100 sm:min-w-[9rem]"
        >
          <div className="stat px-3 py-2">
            <div className="stat-title">{label}</div>
            <div className="stat-value text-base">{value}</div>
          </div>
        </div>
      ))}
    </div>
  );
}
