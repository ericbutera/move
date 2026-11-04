import Link from "next/link";
import { formatDuration } from "@/lib/activityFormatting";
import type { liveRows } from "@/lib/segmentDetail";
export default function RaceRiderCard({
  row,
  index,
}: {
  row: ReturnType<typeof liveRows>[number];
  index: number;
}) {
  return (
    <li
      className="rounded-box border border-base-300 bg-base-100 p-4"
      style={{ borderLeft: `4px solid ${row.color}` }}
    >
      <div className="flex justify-between gap-2">
        <Link
          href={`/activities/${row.effort.activity_id}`}
          className="link font-semibold"
        >
          {index + 1}. {row.effort.title}
        </Link>
        <span className="badge badge-outline">
          {row.gap === 0 ? "Leader" : `+${row.gap?.toFixed(1) ?? "—"}s`}
        </span>
      </div>
      <div className="mt-2 flex justify-between text-sm">
        <span>
          {row.effort.started_at
            ? new Date(row.effort.started_at).toLocaleDateString()
            : "Untimed"}
        </span>
        <span>
          {formatDuration(row.effort.duration_seconds)} ·{" "}
          {Math.round((row.point?.progress ?? 0) * 100)}%
        </span>
      </div>
    </li>
  );
}
