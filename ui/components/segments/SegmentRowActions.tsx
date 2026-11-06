"use client";
import SegmentReportActions from "./SegmentReportActions";
import SegmentDownloadAction from "./SegmentDownloadAction";
import ActionMenu from "../ui/ActionMenu";
import SegmentRebuildAction from "./SegmentRebuildAction";
import { useSegmentMutations } from "@/lib/useSegmentMutations";
import type { Segment } from "@/lib/segments";
type Props = { segment: Segment; onEdit: () => void };

export default function SegmentRowActions({ segment, onEdit }: Props) {
  const mutations = useSegmentMutations(segment.id);
  return (
    <ActionMenu label={`Open actions for ${segment.title}`}>
      <SegmentReportActions id={segment.id} />
      <SegmentRebuildAction mutations={mutations} />
      <li>
        <button type="button" onClick={onEdit}>
          Rename segment
        </button>
      </li>
      <SegmentDownloadAction segment={segment} />
    </ActionMenu>
  );
}
