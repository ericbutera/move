"use client";
import { useMemo, useState } from "react";
import { comparisonChartRows, type ComparisonSignal } from "@/lib/effortChart";
import type { Attempt } from "@/lib/segmentDetail";
import ComparisonSignalSelect from "./ComparisonSignalSelect";
import EffortOverlayChart from "./EffortOverlayChart";
export default function SegmentComparisonChart({
  efforts,
}: {
  efforts: Attempt[];
}) {
  const [signal, setSignal] = useState<ComparisonSignal>("gap");
  const rows = useMemo(
    () => comparisonChartRows(efforts, signal),
    [efforts, signal],
  );
  return (
    <div>
      <ComparisonSignalSelect value={signal} change={setSignal} />
      <EffortOverlayChart rows={rows} efforts={efforts} />
    </div>
  );
}
