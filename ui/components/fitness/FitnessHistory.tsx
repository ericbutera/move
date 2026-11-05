import FitnessChart from "./FitnessChart";
import FitnessSummary from "./FitnessSummary";
import FitnessTrends from "./FitnessTrends";
import type { FitnessDay } from "@/lib/fitness";

export default function FitnessHistory({ points }: { points: FitnessDay[] }) {
  return (
    <>
      <FitnessSummary points={points} />
      <FitnessTrends points={points} />
      <div className="rounded-box border border-base-300 bg-base-200 p-4">
        <h2 className="text-xl font-semibold">Form</h2>
        <p className="text-sm text-base-content/70">
          Negative form reflects fatigue; positive form reflects recovery.
        </p>
        <FitnessChart points={points} fitness={false} fatigue={false} form />
      </div>
      <p className="text-sm text-base-content/70">
        Load is an estimate from recorded duration and configured heart-rate
        zones, falling back to summary heart rate when zones are unavailable.
        Missing heart rate uses a labeled duration-only estimate. It does not
        measure your physiological fitness directly.
      </p>
    </>
  );
}
