"use client";

import FitnessHeader from "./FitnessHeader";
import FitnessHistory from "./FitnessHistory";
import FitnessRange from "./FitnessRange";
import FitnessStatus from "./FitnessStatus";
import { useFitness } from "@/lib/useFitness";

export default function FitnessFreshness() {
  const { months, setMonths, query, rebuild } = useFitness();
  const points = query.data?.points ?? [];
  return (
    <section className="space-y-5">
      <FitnessHeader
        pending={rebuild.isPending}
        onRebuild={() => rebuild.mutate({})}
      />
      <FitnessRange value={months} onChange={setMonths} />
      <FitnessStatus
        loading={query.isPending}
        failed={query.isError || rebuild.isError}
        history={query.data}
      />
      {points.length > 0 && <FitnessHistory points={points} />}
    </section>
  );
}
