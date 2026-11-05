"use client";
import { useMemo, useState } from "react";
import { comparisonChartRows, type ComparisonSignal } from "@/lib/effortChart";
import type { Attempt } from "@/lib/segmentDetail";
import ComparisonSignalSelect from "./ComparisonSignalSelect";
import EffortOverlayChart from "./EffortOverlayChart";
export default function ComparisonSignals({ efforts }: { efforts: Attempt[] }) {
  const [signal, setSignal] = useState<ComparisonSignal>("cadence_rpm");
  const rows = useMemo(
    () => comparisonChartRows(efforts, signal),
    [efforts, signal],
  );
  return (
    <details className="border-t border-base-300 bg-base-100 p-3">
      <summary className="cursor-pointer text-sm font-semibold">
        Compare other signals
      </summary>
      <div className="pt-3">
        <ComparisonSignalSelect value={signal} change={setSignal} />
        <EffortOverlayChart rows={rows} efforts={efforts} />
      </div>
    </details>
  );
}
