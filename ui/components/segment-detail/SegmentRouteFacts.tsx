import { FontAwesomeIcon } from "@fortawesome/react-fontawesome";
import { faRoute } from "@fortawesome/free-solid-svg-icons";
import { useUnitSystem } from "@/lib/unitPreferences";
import {
  formatDistance,
  formatElevation,
  formatGrade,
} from "@/lib/activityFormatting";
import type { Segment } from "@/lib/segments";
export default function SegmentRouteFacts({ segment }: { segment: Segment }) {
  const units = useUnitSystem();
  return (
    <>
      <span className="inline-flex items-center gap-2">
        <FontAwesomeIcon
          icon={faRoute}
          className="h-3.5 w-3.5 text-base-content/40"
          aria-hidden="true"
        />
        {formatDistance(segment.distance_meters, units)}
      </span>
      {segment.average_grade_percent != null && (
        <span>{formatGrade(segment.average_grade_percent)} grade</span>
      )}
      {segment.elevation_change_m != null && (
        <span>
          {formatElevation(Math.abs(segment.elevation_change_m), units)} elev
        </span>
      )}
    </>
  );
}
