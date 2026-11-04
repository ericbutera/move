import type { Attempt } from "@/lib/segmentDetail";
import type { useEffortSelection } from "@/lib/useEffortSelection";
import SegmentEffortRow from "./SegmentEffortRow";
export default function SegmentEffortsTable({
  efforts,
  selection,
}: {
  efforts: Attempt[];
  selection: ReturnType<typeof useEffortSelection>;
}) {
  return (
    <div className="overflow-x-auto">
      <table className="table">
        <thead>
          <tr>
            <th>Compare</th>
            <th>All-time rank</th>
            <th>Activity</th>
            <th>Date</th>
            <th>Time</th>
            <th>Ascent</th>
            <th>Grade</th>
            <th>Earned award</th>
          </tr>
        </thead>
        <tbody>
          {efforts.map((effort) => (
            <SegmentEffortRow
              key={effort.id}
              effort={effort}
              selection={selection}
            />
          ))}
        </tbody>
      </table>
    </div>
  );
}
