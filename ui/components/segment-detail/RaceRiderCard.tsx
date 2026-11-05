import { formatDateTime } from "@/lib/dateFormatting";
import { formatDuration } from "@/lib/activityFormatting";
import { gapLabel } from "@/lib/effortLabels";
import type { LiveRow } from "@/lib/segmentDetail";
import EffortMarker from "./EffortMarker";
import RemoveEffortButton from "./RemoveEffortButton";
import EffortTelemetry from "./EffortTelemetry";
type Props = { row: LiveRow; rider: string; remove: (id: string) => void };
export default function RaceRiderCard({ row, rider, remove }: Props) {
  return (
    <li
      className="group relative w-44 rounded-box bg-base-100 p-3 text-base-content shadow-lg"
      tabIndex={0}
      aria-label={
        row.effort.title + " · " + formatDateTime(row.effort.started_at)
      }
    >
      <div className="flex items-center gap-2">
        <EffortMarker row={row} />
        <span className="truncate font-semibold">{rider}</span>
        <RemoveEffortButton effort={row.effort} remove={remove} />
      </div>
      <div className="mt-1 flex items-center justify-between gap-2 text-xs">
        <span className="text-base-content/70">
          {formatDuration(row.effort.duration_seconds)}
        </span>
        <span
          className={
            "font-semibold " + (row.isLeader ? "text-success" : "text-error")
          }
        >
          {gapLabel(row)}
        </span>
      </div>
      <div className="pointer-events-none absolute bottom-full left-0 z-20 mb-2 hidden w-56 rounded-box border border-base-300 bg-base-100 p-3 text-xs shadow-xl group-hover:block group-focus-within:block group-focus:block">
        <p className="font-semibold">{row.effort.title}</p>
        <p className="my-2 text-base-content/70">
          {formatDateTime(row.effort.started_at)}
        </p>
        <EffortTelemetry point={row.telemetry} />
      </div>
    </li>
  );
}
