"use client";
import Link from "next/link";
import SegmentReportActions from "./SegmentReportActions";
import SegmentDownloadAction from "./SegmentDownloadAction";
import SegmentDeleteAction from "./SegmentDeleteAction";
import ActionMenu from "../ui/ActionMenu";
import SegmentRebuildAction from "./SegmentRebuildAction";
import { useSegmentMutations } from "@/lib/useSegmentMutations";
import type { Segment } from "@/lib/segments";
type Props = { segment: Segment; onEdit: () => void; onDeleted: () => void };

export default function SegmentRowActions({
  segment,
  onEdit,
  onDeleted,
}: Props) {
  const mutations = useSegmentMutations(segment.id);
  return (
    <ActionMenu label={`Open actions for ${segment.title}`}>
      <SegmentReportActions id={segment.id} />
      <SegmentRebuildAction mutations={mutations} />
      <li>
        <button type="button" onClick={onEdit}>
          Edit segment
        </button>
      </li>
      {segment.can_edit_route && (
        <li>
          <Link href={"/segments/builder?segmentId=" + segment.id}>
            Edit route
          </Link>
        </li>
      )}
      <SegmentDownloadAction segment={segment} />
      <SegmentDeleteAction
        segment={segment}
        mutations={mutations}
        onDeleted={onDeleted}
      />
    </ActionMenu>
  );
}
