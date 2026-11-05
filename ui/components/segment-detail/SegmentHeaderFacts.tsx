"use client";
import { formatDateTime } from "@/lib/dateFormatting";
import { FontAwesomeIcon } from "@fortawesome/react-fontawesome";
import { faRoute } from "@fortawesome/free-solid-svg-icons";
import { useUnitSystem } from "@/lib/unitPreferences";
import { formatDistance } from "@/lib/activityFormatting";
import type { Segment } from "@/lib/segments";

export default function SegmentHeaderFacts({ segment }: { segment: Segment }) {
  const units = useUnitSystem();
  return (
    <>
      <div className="mt-4 flex flex-wrap items-center gap-x-4 gap-y-2 text-sm text-base-content/70">
        <span className="inline-flex items-center gap-2">
          <FontAwesomeIcon
            icon={faRoute}
            className="h-3.5 w-3.5 text-base-content/40"
            aria-hidden="true"
          />
          {formatDistance(segment.distance_meters, units)}
        </span>
        <span className="badge badge-outline uppercase">{segment.format}</span>
        <span
          className={`badge ${segment.mode === "dh" ? "badge-warning" : "badge-outline"}`}
        >
          {segment.mode.toUpperCase()} mode
        </span>
        <span className="badge badge-ghost">
          {segment.statistics?.effort_count ?? "—"} efforts
        </span>
      </div>
      <div className="mt-2 flex flex-wrap items-center gap-2 text-xs text-base-content/60">
        <span>
          Imported{" "}
          <time dateTime={segment.created_at}>
            {formatDateTime(segment.created_at)}
          </time>{" "}
          from {segment.original_filename}
        </span>
      </div>
    </>
  );
}
