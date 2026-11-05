import type { Attempt } from "@/lib/segmentDetail";
import type { useEffortSelection } from "@/lib/useEffortSelection";
import DataGrid from "../ui/DataGrid";
import SegmentEffortRow from "./SegmentEffortRow";

export default function SegmentEffortsTable({
  efforts,
  selection,
}: {
  efforts: Attempt[];
  selection: ReturnType<typeof useEffortSelection>;
}) {
  return (
    <DataGrid
      label="Segment efforts"
      columns={["Place", "Compare", "Time", "Activity", "Date"]}
      className="table-pin-rows table-sm min-w-[44rem]"
    >
      {efforts.map((effort) => (
        <SegmentEffortRow
          key={effort.id}
          effort={effort}
          selection={selection}
        />
      ))}
    </DataGrid>
  );
}
