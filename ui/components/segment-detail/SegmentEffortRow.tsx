import EffortElevationCells from "@/components/segments/EffortElevationCells";
import Link from "next/link";
import { formatDuration } from "@/lib/activityFormatting";
import type { Attempt } from "@/lib/segmentDetail";
type Props = {
  effort: Attempt;
  selection: { selected: string[]; toggle: (id: string) => void };
};
export default function SegmentEffortRow({ effort, selection }: Props) {
  const checked = selection.selected.includes(effort.id);
  return (
    <tr>
      <td>
        <input
          type="checkbox"
          className="checkbox checkbox-sm"
          aria-label={`Compare ${effort.title}`}
          checked={checked}
          disabled={
            !checked &&
            (selection.selected.length >= 8 || effort.duration_seconds == null)
          }
          onChange={() => selection.toggle(effort.id)}
        />
      </td>
      <td>{effort.rank == null ? "—" : `#${effort.rank}`}</td>
      <td>
        <Link className="link" href={`/activities/${effort.activity_id}`}>
          {effort.title}
        </Link>
      </td>
      <td>
        {effort.started_at
          ? new Date(effort.started_at).toLocaleDateString()
          : "Untimed"}
      </td>
      <td>{formatDuration(effort.duration_seconds)}</td>
      <EffortElevationCells
        ascent={effort.ascent_m}
        grade={effort.average_grade_percent}
      />
      <td>{effort.award?.replaceAll("-", " ") ?? "—"}</td>
    </tr>
  );
}
