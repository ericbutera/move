"use client";

import { activityDuration } from "@/lib/activityDuration";
import { useUnitSystem } from "@/lib/unitPreferences";

import InfoTooltip from "../ui/InfoTooltip";
import { classNames } from "@/lib/classNames";
import { relativeEffortDescription } from "@/lib/relativeEffort";
import AppCard from "../ui/AppCard";
import type { ActivitySummary } from "@/lib/activitySummary";
import {
  formatDistance,
  formatElevation,
  formatRelativeEffort,
  type UnitSystem,
} from "@/lib/activityFormatting";

type Props = { activity: ActivitySummary };

export default function ActivityMetricsSummary({ activity }: Props) {
  const units = useUnitSystem();
  const values = summaryValues(activity, units);
  return (
    <AppCard as="section" aria-label="Activity summary">
      <div className="grid gap-x-6 gap-y-4 sm:grid-cols-2 xl:grid-cols-4">
        {values.map(({ label, value, color, help }) => (
          <div key={label} className="min-w-0">
            <div
              className={classNames(
                "truncate text-3xl font-semibold sm:text-4xl",
                color ?? "text-base-content",
              )}
            >
              {value}
            </div>
            <div className="mt-1 flex items-center gap-1 text-sm text-base-content/60">
              {label}
              {help && (
                <InfoTooltip
                  label="Relative effort details"
                  tip={help}
                  icon="help"
                />
              )}
            </div>
          </div>
        ))}
      </div>
    </AppCard>
  );
}

type SummaryValue = {
  label: string;
  value: string;
  color?: string;
  help?: string;
};

function summaryValues(
  activity: ActivitySummary,
  units: UnitSystem,
): SummaryValue[] {
  const metrics = activity.metrics;
  return [
    { label: "Distance", value: formatDistance(metrics.distance_m, units) },
    activityDuration(metrics),
    { label: "Elevation", value: formatElevation(metrics.ascent_m, units) },
    {
      label: "Relative effort",
      value: formatRelativeEffort(activity.relative_effort),
      color: "text-error",
      help: relativeEffortDescription(activity.relative_effort_method),
    },
  ];
}
