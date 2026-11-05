import FitnessForm from "./FitnessForm";
import FitnessSummary from "./FitnessSummary";
import FitnessTrends from "./FitnessTrends";
import type { FitnessHistoryData } from "@/lib/fitnessSummary";

export default function FitnessHistory({
  history,
}: {
  history: FitnessHistoryData;
}) {
  const points = history.points;
  return (
    <>
      <FitnessSummary history={history} />
      <FitnessTrends points={points} />
      <FitnessForm points={points} />
      <p className="text-sm text-base-content/70">
        Load is an estimate from recorded duration and configured heart-rate
        zones, falling back to summary heart rate when zones are unavailable.
        Missing heart rate uses a labeled duration-only estimate. It does not
        measure your physiological fitness directly.
      </p>
    </>
  );
}
