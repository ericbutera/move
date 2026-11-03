"use client";

import { useId, useMemo, useState } from "react";
import AppCard from "../ui/AppCard";
import CardHeader from "../ui/CardHeader";
import ActivityEmptyState from "./ActivityEmptyState";
import ActivitySignalControls from "./ActivitySignalControls";
import ActivitySignalChart from "./ActivitySignalChart";
import { signalSeries, type SignalKey } from "@/lib/activitySignals";
import type { ChartPoint } from "@/lib/activityAnalysis";

export default function ActivitySignalsCard({
  points,
}: {
  points: ChartPoint[];
}) {
  const id = useId();
  const [visible, setVisible] = useState<SignalKey[]>([
    "heartRate",
    "elevation",
  ]);
  const available = useMemo(() => signalSeries(points), [points]);
  const selected = available.filter((series) => visible.includes(series.key));
  function toggle(key: SignalKey) {
    setVisible((current) =>
      current.includes(key)
        ? current.filter((value) => value !== key)
        : [...current, key],
    );
  }
  return (
    <AppCard as="section" aria-label="Ride signals">
      <CardHeader className="mb-3" title="Ride signals" />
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
    </AppCard>
  );
}
