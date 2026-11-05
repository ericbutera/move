import type { ReactNode } from "react";
import InfoTooltip from "../ui/InfoTooltip";
type Props = { pending: boolean; onRebuild: () => void; children: ReactNode };

export default function FitnessHeader(props: Props) {
  return (
    <header className="flex flex-wrap items-start justify-between gap-4">
      <div>
        <p className="text-sm text-base-content/60">Training load</p>
        <div className="mt-2 flex items-center gap-2">
          <h1 className="text-4xl font-semibold">Fitness &amp; Freshness</h1>
          <InfoTooltip
            label="Fitness and freshness details"
            tip="Fitness follows 42 days of estimated cycling load; fatigue follows 7 days. Form is fitness minus fatigue. Rest days reduce both. Dates use UTC."
          />
        </div>
      </div>
      <div className="flex flex-wrap items-center gap-3">
        {props.children}
        <button
          type="button"
          className="btn btn-sm"
          disabled={props.pending}
          onClick={props.onRebuild}
        >
          {props.pending ? "Queuing…" : "Rebuild history"}
        </button>
      </div>
    </header>
  );
}
