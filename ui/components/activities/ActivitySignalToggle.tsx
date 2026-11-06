import { FontAwesomeIcon } from "@fortawesome/react-fontawesome";
import { faCheck } from "@fortawesome/free-solid-svg-icons";
import type { SignalSeries } from "@/lib/activitySignals";

type Props = {
  series: SignalSeries;
  selected: boolean;
  summaryId: string;
  onToggle: () => void;
};

export default function ActivitySignalToggle(props: Props) {
  const { series, selected, summaryId, onToggle } = props;
  const description = `${summaryId}-${series.key}`;
  return (
    <button
      type="button"
      className={`grid min-w-0 grid-cols-[auto_minmax(0,1fr)_auto] items-center gap-x-2 gap-y-1 rounded-box border px-3 py-2 text-left text-sm transition-colors hover:bg-base-200 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 ${selected ? "bg-base-200" : "border-base-300 bg-base-100"}`}
      style={{ borderColor: selected ? series.color : undefined }}
      aria-label={series.label}
      aria-describedby={description}
      aria-pressed={selected}
      onClick={onToggle}
    >
      <span
        aria-hidden="true"
        className={`h-2.5 w-2.5 shrink-0 rounded-full ${series.dotClass}`}
      />
      <span className="whitespace-nowrap font-medium">{series.label}</span>
      <span
        id={description}
        className="col-start-2 row-start-2 whitespace-nowrap text-xs text-base-content/70"
      >
        {series.summary}
      </span>
      <span
        className="col-start-3 row-start-1 row-span-2 inline-flex w-3 shrink-0"
        aria-hidden="true"
      >
        {selected && <FontAwesomeIcon icon={faCheck} />}
      </span>
    </button>
  );
}
