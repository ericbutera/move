import Link from "next/link";
import { formatDuration } from "@/lib/activityFormatting";
import type { Attempt } from "@/lib/segmentDetail";

export default function SegmentEffortTime({ effort }: { effort: Attempt }) {
  return (
    <Link
      href={`/activities/${effort.activity_id}`}
      className="transition hover:text-primary"
      title={effort.title}
    >
      {formatDuration(effort.duration_seconds)}
    </Link>
  );
}
