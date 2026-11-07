import SegmentStar from "./SegmentStar";
import Link from "next/link";
import type { Segment } from "@/lib/segments";
import SegmentProcessingNotice from "./SegmentProcessingNotice";
import SegmentManagementCell from "./SegmentManagementCell";

export default function SegmentTitle({ segment }: { segment: Segment }) {
  return (
    <div className="min-w-0">
      <div className="flex items-center gap-2">
        <SegmentStar segment={segment} />
        <Link
          href={`/segments/${segment.id}`}
          className="font-medium text-base-content transition hover:text-primary"
        >
          {segment.title}
        </Link>
        <SegmentManagementCell segment={segment} />
      </div>
      <div className="mt-1 text-xs text-base-content/60">
        Imported from {segment.original_filename}
      </div>
      <SegmentProcessingNotice segment={segment} />
    </div>
  );
}
