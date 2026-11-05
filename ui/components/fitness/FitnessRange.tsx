import { fitnessRanges, type FitnessRangeValue } from "@/lib/fitness";

type Props = {
  value: FitnessRangeValue;
  onChange: (range: FitnessRangeValue) => void;
};

export default function FitnessRange(props: Props) {
  return (
    <div className="join flex-wrap" aria-label="Fitness date range">
      {fitnessRanges.map((range) => (
        <button
          key={range.value}
          type="button"
          className={`join-item btn btn-sm ${props.value === range.value ? "btn-primary" : "btn-ghost"}`}
          aria-pressed={props.value === range.value}
          onClick={() => props.onChange(range.value)}
        >
          {range.label}
        </button>
      ))}
    </div>
  );
}
