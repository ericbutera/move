"use client";

import { useState } from "react";
import FitnessChart from "./FitnessChart";
import type { FitnessDay } from "@/lib/fitness";

export default function FitnessTrends({ points }: { points: FitnessDay[] }) {
  const [fitness, setFitness] = useState(true);
  const [fatigue, setFatigue] = useState(true);
  const choices = [
    { label: "Fitness", active: fitness, toggle: () => setFitness(!fitness) },
    { label: "Fatigue", active: fatigue, toggle: () => setFatigue(!fatigue) },
  ];
  return (
    <div className="rounded-box border border-base-300 bg-base-200 p-4">
      <div className="flex flex-wrap items-center gap-3">
        <h2 className="mr-auto text-xl font-semibold">Fitness and fatigue</h2>
        {choices.map((choice) => (
          <button
            key={choice.label}
            type="button"
            className="btn btn-sm"
            aria-pressed={choice.active}
            onClick={choice.toggle}
          >
            {choice.label}
          </button>
        ))}
      </div>
      <FitnessChart points={points} fitness={fitness} fatigue={fatigue} />
    </div>
  );
}
