"use client";

import { useUnitSystem } from "@/lib/unitPreferences";

import Link from "next/link";
import { formatDistance } from "@/lib/activityFormatting";
import type { Segment } from "@/lib/segments";
import SegmentManagementCell from "./SegmentManagementCell";
import SegmentStar from "./SegmentStar";
import SegmentStatistics from "./SegmentStatistics";

type Props = { segment: Segment; onDeleted: () => void };

export default function SegmentRow({ segment, onDeleted }: Props) {
  const units = useUnitSystem();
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
        <SegmentStatistics statistics={segment.statistics} />
      </td>
      <SegmentManagementCell segment={segment} onDeleted={onDeleted} />
    </tr>
  );
}
