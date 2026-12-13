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
    <dl className="mt-2 grid grid-cols-2 gap-x-4 gap-y-2 border-t border-base-300 pt-2 sm:grid-cols-3 md:grid-cols-5">
      {activityTiles(metrics, units).map(({ label, value }) => (
        <div key={label} className="min-w-0">
          <dt className="text-xs leading-tight text-base-content/60">
            {label}
          </dt>
          <dd className="text-base leading-tight font-semibold tabular-nums">
            {value}
          </dd>
        </div>
      ))}
    </dl>
  );
}
