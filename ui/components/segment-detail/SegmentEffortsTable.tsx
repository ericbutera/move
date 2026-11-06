import type { Attempt } from "@/lib/segmentDetail";
import {
  OVERALL_RANK_HELP,
  CURRENT_PERSONAL_RANK_HELP,
  EARNED_PERSONAL_RANK_HELP,
} from "@/lib/segmentAchievements";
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
      columns={[
        "Place",
        "Compare",
        "Time",
        { label: "Overall", tip: OVERALL_RANK_HELP },
        { label: "Personal", tip: CURRENT_PERSONAL_RANK_HELP },
        { label: "Earned", tip: EARNED_PERSONAL_RANK_HELP },
        "Activity",
        "Date",
      ]}
      className="table-pin-rows table-sm min-w-[54rem]"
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
