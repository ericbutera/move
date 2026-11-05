import type { EffortPoint } from "@/lib/segmentDetail";
import {
  formatCadence,
  formatHeartRate,
  formatPower,
  formatSpeed,
} from "@/lib/activityFormatting";
import { useUnitSystem } from "@/lib/unitPreferences";
export default function EffortTelemetry({
  point,
}: {
  point: EffortPoint | null;
}) {
  const units = useUnitSystem();
  return (
    <dl className="grid grid-cols-2 gap-x-3 gap-y-1 text-xs tabular-nums">
      <dt>Speed</dt>
      <dd className="text-right">{formatSpeed(point?.speed_mps, units)}</dd>
      <dt>Heart rate</dt>
      <dd className="text-right">{formatHeartRate(point?.heart_rate_bpm)}</dd>
      <dt>Cadence</dt>
      <dd className="text-right">{formatCadence(point?.cadence_rpm)}</dd>
      <dt>Power</dt>
      <dd className="text-right">{formatPower(point?.power_w)}</dd>
    </dl>
  );
}
