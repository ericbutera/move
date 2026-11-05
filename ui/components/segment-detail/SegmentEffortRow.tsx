import { formatDateTime } from "@/lib/dateFormatting";
import Link from "next/link";
import SegmentEffortTime from "./SegmentEffortTime";
import type { Attempt } from "@/lib/segmentDetail";
import SegmentEffortCompare from "./SegmentEffortCompare";
type Props = {
  effort: Attempt;
  selection: { selected: string[]; toggle: (id: string) => void };
};

export default function SegmentEffortRow({ effort, selection }: Props) {
  const selected = selection.selected.includes(effort.id);
  return (
    <tr
      className={effort.rank === 1 ? "bg-primary/10" : undefined}
      data-selected={selected}
    >
      <td className="font-mono text-sm font-semibold tabular-nums text-base-content/70">
        {effort.rank ?? "—"}
      </td>
      <td>
        <SegmentEffortCompare effort={effort} selection={selection} />
      </td>
      <td className="font-semibold text-base-content">
        <SegmentEffortTime effort={effort} />
      </td>
      <td>
        <Link
          className="transition hover:text-primary"
          href={`/activities/${effort.activity_id}`}
        >
          {effort.title}
        </Link>
      </td>
      <td className="whitespace-nowrap text-sm text-base-content/70">
        {effort.started_at ? (
          <time dateTime={effort.started_at}>
            {formatDateTime(effort.started_at)}
          </time>
        ) : (
          "Untimed"
        )}
      </td>
    </tr>
  );
}
