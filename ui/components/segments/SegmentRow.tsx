"use client";

import { useUnitSystem } from "@/lib/unitPreferences";

import { useState } from "react";
import Link from "next/link";
import { formatDistance } from "@/lib/activityFormatting";
import type { Segment } from "@/lib/segments";
import SegmentEditModal from "./SegmentEditModal";
import SegmentRowActions from "./SegmentRowActions";
import SegmentStar from "./SegmentStar";

type Props = { segment: Segment; onDeleted: () => void };

export default function SegmentRow({ segment, onDeleted }: Props) {
  const units = useUnitSystem();
  const [editing, setEditing] = useState(false);
  return (
    <tr>
      <td>
        <SegmentStar segment={segment} />
      </td>
      <td>
        <Link href={`/segments/${segment.id}`} className="link font-medium">
          {segment.title}
        </Link>
        <div className="text-xs text-base-content/60">
          {segment.original_filename}
        </div>
      </td>
      <td>
        <span className="badge badge-outline uppercase">{segment.mode}</span>
      </td>
      <td className="uppercase">{segment.format}</td>
      <td className="whitespace-nowrap">
        {formatDistance(segment.distance_meters, units)}
      </td>
      <td>
        <SegmentRowActions
          segment={segment}
          onEdit={() => setEditing(true)}
          onDeleted={onDeleted}
        />
        {editing && (
          <SegmentEditModal
            segment={segment}
            onClose={() => setEditing(false)}
          />
        )}
      </td>
    </tr>
  );
}
