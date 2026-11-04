import { fitnessRanges } from "@/lib/fitness";

type Props = { value: number; onChange: (months: number) => void };

export default function FitnessRange(props: Props) {
  return (
    <div className="flex flex-wrap gap-2" aria-label="Fitness date range">
      {fitnessRanges.map((range) => (
        <button
          key={range.months}
          type="button"
          className={`btn btn-sm ${props.value === range.months ? "btn-primary" : "btn-ghost"}`}
          aria-pressed={props.value === range.months}
          onClick={() => props.onChange(range.months)}
        >
          {range.label}
        </button>
      ))}
    </div>
  );
}
