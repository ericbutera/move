"use client";

import { useUnitSystem } from "@/lib/unitPreferences";

import { useId, useMemo, useState } from "react";
import ActivityEmptyState from "./ActivityEmptyState";
import ActivitySignalControls from "./ActivitySignalControls";
import ActivitySignalChart from "./ActivitySignalChart";
import { signalSeries, type SignalKey } from "@/lib/activitySignals";
import type { ChartPoint } from "@/lib/activityAnalysis";

type Props = { points: ChartPoint[] };

export default function ActivitySignalLayers({ points }: Props) {
  const units = useUnitSystem();
  const id = useId();
  const [visible, setVisible] = useState<SignalKey[]>([
    "heartRate",
    "elevation",
  ]);
  const available = useMemo(() => signalSeries(points, units), [points, units]);
  const selected = available.filter((series) => visible.includes(series.key));
  function toggle(key: SignalKey) {
    setVisible((current) =>
      current.includes(key)
        ? current.filter((value) => value !== key)
        : [...current, key],
    );
  }

  return (
    <>
      {" "}
      <ActivitySignalControls
        id={id}
        series={available}
        visible={visible}
        onToggle={toggle}
      />
      {selected.length > 0 ? (
        <ActivitySignalChart points={points} series={selected} />
      ) : (
        <ActivityEmptyState>
          {available.length > 0
            ? "Turn on at least one signal layer to render the chart."
            : "No ride signals are available for this activity."}
        </ActivityEmptyState>
      )}
    </>
  );
}
