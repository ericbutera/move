"use client";

import { useState } from "react";
import type { Segment } from "@/lib/segments";
import SegmentEditModal from "./SegmentEditModal";
import SegmentRowActions from "./SegmentRowActions";

type Props = { segment: Segment };

export default function SegmentManagementCell({ segment }: Props) {
  const [editing, setEditing] = useState(false);
  if (segment.can_manage === false) return null;
  return (
    <>
      <SegmentRowActions segment={segment} onEdit={() => setEditing(true)} />
      {editing && (
        <SegmentEditModal segment={segment} onClose={() => setEditing(false)} />
      )}
    </>
  );
}
