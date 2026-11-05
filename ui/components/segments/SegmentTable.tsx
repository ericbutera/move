import DataGrid from "../ui/DataGrid";
import SegmentRow from "./SegmentRow";
import type { Segment } from "@/lib/segments";

export default function SegmentTable({
  segments,
  onDeleted,
}: {
  segments: Segment[];
  onDeleted: () => void;
}) {
  return (
    <DataGrid
      label="Saved segments"
      columns={["Segment", "Type", "Format", "Efforts", "Distance", "Your PR"]}
      className="table-zebra"
    >
      {segments.map((segment) => (
        <SegmentRow key={segment.id} segment={segment} onDeleted={onDeleted} />
      ))}
    </DataGrid>
  );
}
