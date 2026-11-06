import { FontAwesomeIcon } from "@fortawesome/react-fontawesome";
import { faMinus, faPlus } from "@fortawesome/free-solid-svg-icons";
import type { Attempt } from "@/lib/segmentDetail";
import { EFFORT_COLORS } from "@/lib/segmentDetail";

type Props = {
  effort: Attempt;
  selection: { selected: string[]; toggle: (id: string) => void };
};

export default function SegmentEffortCompare({ effort, selection }: Props) {
  const index = selection.selected.indexOf(effort.id);
  const checked = index >= 0;
  return (
    <div className="flex items-center gap-1.5">
      <span
        aria-hidden="true"
        className="inline-flex h-5 w-5 shrink-0 items-center justify-center text-[0.65rem] font-semibold text-white"
        style={checked ? { backgroundColor: EFFORT_COLORS[index] } : undefined}
      >
        {checked ? index + 1 : null}
      </span>
      <button
        type="button"
        className="btn btn-ghost btn-xs btn-circle"
        aria-label={`${checked ? "Remove" : "Add"} ${effort.title} ${checked ? "from" : "to"} comparison`}
        aria-pressed={checked}
        disabled={
          !checked &&
          (selection.selected.length >= 8 || effort.duration_seconds == null)
        }
        onClick={() => selection.toggle(effort.id)}
      >
        <FontAwesomeIcon
          icon={checked ? faMinus : faPlus}
          className="h-3.5 w-3.5"
          aria-hidden="true"
        />
      </button>
    </div>
  );
}
