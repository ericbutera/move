"use client";
import { useUnitSystem } from "@/lib/unitPreferences";
import { formatDistance, formatDuration } from "@/lib/activityFormatting";
import type { Segment } from "@/lib/segments";
import SegmentTitle from "./SegmentTitle";

export default function SegmentRow({
  segment,
  onDeleted,
}: {
  segment: Segment;
  onDeleted: () => void;
}) {
  const units = useUnitSystem();
  return (
    <tr>
      <td>
        <SegmentTitle segment={segment} onDeleted={onDeleted} />
      </td>
      <td className="whitespace-nowrap">
        <span
          className={`badge badge-outline font-semibold uppercase ${segment.mode === "dh" ? "badge-warning" : "badge-info"}`}
        >
          {segment.mode}
        </span>
      </td>
      <td className="whitespace-nowrap">
        <span className="badge badge-outline uppercase">{segment.format}</span>
      </td>
      <td className="whitespace-nowrap font-semibold">
        {segment.statistics?.effort_count ?? "—"}
      </td>
      <td className="whitespace-nowrap">
        {formatDistance(segment.distance_meters, units)}
      </td>
      <td className="whitespace-nowrap">
        {formatDuration(segment.statistics?.best_seconds)}
      </td>
    </tr>
  );
}
