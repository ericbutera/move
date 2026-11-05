import { fitnessSummary, type FitnessHistoryData } from "@/lib/fitnessSummary";
import FitnessMetric from "./FitnessMetric";
export default function FitnessSummary({
  history,
}: {
  history: FitnessHistoryData;
}) {
  return (
    <dl className="grid gap-3 md:grid-cols-2 xl:grid-cols-4">
      {fitnessSummary(history).map((metric) => (
        <FitnessMetric key={metric.label} metric={metric} />
      ))}
    </dl>
  );
}
