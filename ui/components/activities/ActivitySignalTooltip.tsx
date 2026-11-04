"use client";

import { useUnitSystem } from "@/lib/unitPreferences";

import { elapsedAxisLabel, signalValue } from "@/lib/activitySignals";

type Props = {
  active?: boolean;
  label?: number | string;
  payload?: ReadonlyArray<{
    dataKey?: number | string;
    name?: number | string;
    color?: string;
    value?: number;
  }>;
};

export default function ActivitySignalTooltip(props: Props) {
  const units = useUnitSystem();
  if (!props.active || !props.payload?.length) return null;
  return (
    <div className="rounded-box border border-base-300 bg-base-100 px-3 py-3 shadow-lg">
      <p className="text-sm font-semibold text-base-content">
        {elapsedAxisLabel(Number(props.label ?? 0))}
      </p>
      <div className="mt-2 space-y-1.5 text-sm text-base-content/75">
        {props.payload.map((entry) => (
          <div key={entry.dataKey} className="flex items-center gap-2">
            <span
              aria-hidden="true"
              className="inline-block h-2.5 w-2.5 rounded-full"
              style={{ backgroundColor: entry.color }}
            />
            <span className="font-medium text-base-content">{entry.name}</span>
            <span>
              {signalValue(String(entry.dataKey), entry.value, units)}
            </span>
          </div>
        ))}
      </div>
    </div>
  );
}
