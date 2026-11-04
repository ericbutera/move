"use client";

import { useState } from "react";
import type { Segment } from "@/lib/segments";
import SegmentEditModal from "./SegmentEditModal";
import SegmentRowActions from "./SegmentRowActions";

type Props = { segment: Segment; onDeleted: () => void };

export default function SegmentManagementCell({ segment, onDeleted }: Props) {
  const [editing, setEditing] = useState(false);
  return (
    <td>
      <SegmentRowActions
        segment={segment}
        onEdit={() => setEditing(true)}
        onDeleted={onDeleted}
      />
      {editing && (
        <SegmentEditModal segment={segment} onClose={() => setEditing(false)} />
      )}
    </td>
  );
}
