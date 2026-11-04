import type { Segment } from "@/lib/segments";
import SegmentRow from "./SegmentRow";

type Props = { segments: Segment[]; onDeleted: () => void };

export default function SegmentTable({ segments, onDeleted }: Props) {
  return (
    <div className="overflow-x-auto">
      <table className="table table-zebra">
        <caption className="sr-only">Saved segments</caption>
        <thead>
          <tr>
            <th>Star</th>
            <th>Segment</th>
            <th>Type</th>
            <th>Format</th>
            <th>Distance</th>
            <th>Results</th>
            <th>Manage</th>
          </tr>
        </thead>
        <tbody>
          {segments.map((segment) => (
            <SegmentRow
              key={segment.id}
              segment={segment}
              onDeleted={onDeleted}
            />
          ))}
        </tbody>
      </table>
    </div>
  );
}
