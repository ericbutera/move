"use client";
import type { ComparisonSignal } from "@/lib/effortChart";
const signals = {
  gap: "Gap (seconds)",
  elapsed_seconds: "Elapsed time",
  heart_rate_bpm: "Heart rate",
  cadence_rpm: "Cadence",
  power_w: "Power",
  speed_mps: "Speed",
  elevation_m: "Elevation",
};
export default function ComparisonSignalSelect({
  value,
  change,
}: {
  value: ComparisonSignal;
  change: (value: ComparisonSignal) => void;
}) {
  return (
    <label className="flex items-center gap-2">
      Compare
      <select
        className="select select-sm"
        value={value}
        onChange={(e) => change(e.target.value as ComparisonSignal)}
      >
        {Object.entries(signals).map(([key, label]) => (
          <option key={key} value={key}>
            {label}
          </option>
        ))}
      </select>
    </label>
  );
}
