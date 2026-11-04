type Props = { pending: boolean; onRebuild: () => void };

export default function FitnessHeader(props: Props) {
  return (
    <header className="flex flex-wrap items-start justify-between gap-3">
      <div>
        <h1 className="text-3xl font-semibold">Fitness &amp; Freshness</h1>
        <p className="mt-2 max-w-3xl text-sm text-base-content/70">
          Fitness follows 42 days of estimated cycling load; fatigue follows 7
          days. Form is fitness minus fatigue. Rest days reduce both. Dates use
          UTC.
        </p>
      </div>
      <button
        type="button"
        className="btn btn-sm"
        disabled={props.pending}
        onClick={props.onRebuild}
      >
        {props.pending ? "Queuing…" : "Rebuild history"}
      </button>
    </header>
  );
}
