"use client";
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
      <SegmentRebuildAction mutations={mutations} />
      <li>
        <button type="button" onClick={onEdit}>
          Edit segment
        </button>
      </li>
      <SegmentDownloadAction segment={segment} />
      <SegmentDeleteAction
        segment={segment}
        mutations={mutations}
        onDeleted={onDeleted}
      />
    </ActionMenu>
  );
}
