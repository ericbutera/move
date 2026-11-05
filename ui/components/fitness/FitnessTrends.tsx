"use client";

import { useState } from "react";
import FitnessSeriesControl from "./FitnessSeriesControl";
import { FITNESS_COLORS } from "@/lib/fitnessPresentation";
import FitnessChart from "./FitnessChart";
import type { FitnessDay } from "@/lib/fitness";

export default function FitnessTrends({ points }: { points: FitnessDay[] }) {
  const [fitness, setFitness] = useState(true);
  const [fatigue, setFatigue] = useState(true);
  const choices = [
    {
      label: "Fitness",
      color: FITNESS_COLORS.fitness,
      active: fitness,
      toggle: () => setFitness(!fitness),
    },
    {
      label: "Fatigue",
      color: FITNESS_COLORS.fatigue,
      active: fatigue,
      toggle: () => setFatigue(!fatigue),
    },
  ];
  return (
    <div className="rounded-box border border-base-300 bg-base-200 p-4">
      <div
        className="mb-3 flex flex-wrap gap-2 text-xs text-base-content/75"
        aria-label="Fitness chart legend"
      >
        <FitnessSeriesControl
          label="Load"
          color={FITNESS_COLORS.training_load}
        />
        {choices.map((choice) => (
          <FitnessSeriesControl
            key={choice.label}
            label={choice.label}
            color={choice.color}
            active={choice.active}
            onClick={choice.toggle}
          />
        ))}
      </div>
      <FitnessChart points={points} fitness={fitness} fatigue={fatigue} />
    </div>
  );
}
