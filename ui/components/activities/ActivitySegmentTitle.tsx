import Link from "next/link";
import type { SegmentGroup } from "@/lib/activitySegments";
import SegmentStar from "../segments/SegmentStar";

type Props = { group: SegmentGroup; color: string };

export default function ActivitySegmentTitle({ group, color }: Props) {
  return (
    <div className="flex min-w-0 items-center gap-2">
      <SegmentStar
        segment={{
          id: group.segment_id,
          title: group.title,
          starred: group.starred,
        }}
      />
      <span
        aria-hidden="true"
        className="status status-lg shrink-0 rounded-full bg-none shadow-none"
        style={{ backgroundColor: color }}
      />
      <Link
        className="link link-hover truncate font-semibold"
        href={`/segments/${group.segment_id}`}
      >
        {group.title}
      </Link>
    </div>
  );
}
