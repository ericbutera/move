import { formatDateTime } from "@/lib/dateFormatting";
import { fitnessNumber, type FitnessDay } from "@/lib/fitness";
type Props = {
  active?: boolean;
  payload?: ReadonlyArray<{ payload?: FitnessDay }>;
  form?: boolean;
};
const METRICS = [
  { key: "training_load", label: "Training load" },
  { key: "fitness", label: "Fitness" },
  { key: "fatigue", label: "Fatigue" },
  { key: "form", label: "Form" },
] as const;
export default function FitnessTooltip({ active, payload, form }: Props) {
  const point = payload?.[0]?.payload;
  if (!active || !point) return null;
  const metrics = form ? METRICS.filter(({ key }) => key === "form") : METRICS;
  return (
    <div className="rounded-box border border-base-300 bg-base-100 px-3 py-3 shadow-lg">
      <p className="text-sm font-semibold text-base-content">
        {formatDateTime(point.date)}
      </p>
      <dl className="mt-2 space-y-1.5 text-sm text-base-content/75">
        {metrics.map(({ key, label }) => (
          <div key={key} className="flex items-center justify-between gap-4">
            <dt>{label}</dt>
            <dd className="font-medium text-base-content">
              {fitnessNumber(point[key])}
            </dd>
          </div>
        ))}
      </dl>
    </div>
  );
}
