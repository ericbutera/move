"use client";

import AppCard from "../ui/AppCard";
import FitnessHeader from "./FitnessHeader";
import FitnessHistory from "./FitnessHistory";
import FitnessRange from "./FitnessRange";
import FitnessStatus from "./FitnessStatus";
import { useFitness } from "@/lib/useFitness";

export default function FitnessFreshness() {
  const { range, setRange, query, rebuild } = useFitness();
  const points = query.data?.points ?? [];
  return (
    <AppCard
      as="section"
      aria-label="Fitness and freshness"
      bodyClassName="gap-6"
    >
      <FitnessHeader
        pending={rebuild.isPending}
        onRebuild={() => rebuild.mutate({})}
      >
        <FitnessRange value={range} onChange={setRange} />
      </FitnessHeader>
      <FitnessStatus
        loading={query.isPending}
        failed={query.isError || rebuild.isError}
        error={query.error ?? rebuild.error}
        history={query.data}
      />
      {points.length > 0 && query.data && (
        <FitnessHistory history={query.data} />
      )}
    </AppCard>
  );
}
