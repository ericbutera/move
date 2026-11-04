import type { FitnessDay } from "@/lib/fitness";
import { fitnessNumber } from "@/lib/fitness";

export default function FitnessSummary({ points }: { points: FitnessDay[] }) {
  const latest = points.at(-1);
  const load = points
    .slice(-7)
    .reduce((total, point) => total + point.training_load, 0);
  const values = [
    ["Current fitness", latest?.fitness],
    ["Current fatigue", latest?.fatigue],
    ["Current form", latest?.form],
    ["Last 7 day load", load],
  ] as const;
  return (
    <dl className="grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
      {values.map(([label, value]) => (
        <div key={label} className="rounded-box bg-base-200 p-4">
          <dt className="text-sm text-base-content/70">{label}</dt>
          <dd className="mt-2 text-3xl font-semibold tabular-nums">
            {fitnessNumber(value)}
          </dd>
        </div>
      ))}
    </dl>
  );
}
