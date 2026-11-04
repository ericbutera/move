import ActivitySegmentRow from "./ActivitySegmentRow";
import type { SegmentEffort } from "@/lib/activityAnalysis";
import ActivityEmptyState from "./ActivityEmptyState";

export default function ActivitySegmentsTable({
  efforts,
}: {
  efforts: SegmentEffort[];
}) {
  if (efforts.length === 0)
    return (
      <ActivityEmptyState>
        No matched segments are available for this activity.
      </ActivityEmptyState>
    );
  return (
    <div className="overflow-x-auto rounded-box border border-base-300">
      <table
        className="table table-sm table-zebra"
        aria-label="Matched segments"
      >
        <thead>
          <tr>
            <th>Segment</th>
            <th>Time</th>
            <th>Distance</th>
            <th>Ascent</th>
            <th>Grade</th>
            <th>Overall</th>
            <th>Personal</th>
          </tr>
        </thead>
        <tbody>
          {efforts.map((effort) => (
            <ActivitySegmentRow key={effort.id} effort={effort} />
          ))}
        </tbody>
      </table>
    </div>
  );
}
