import type { SplitSection, SplitControls } from "@/lib/segmentSplits";
import DataGrid from "../ui/DataGrid";
import SegmentSplitRow from "./SegmentSplitRow";
export default function SegmentSplitTable({
  sections,
  count,
  controls,
}: {
  sections: SplitSection[];
  count: number;
  controls: SplitControls;
}) {
  return (
    <DataGrid
      label="Segment split times"
      columns={[
        "Section",
        "Selected split",
        "Best",
        "Available",
        "Best ride",
        "Speed",
      ]}
    >
      {sections.map((section) => (
        <SegmentSplitRow
          key={section.number}
          section={section}
          count={count}
          controls={controls}
        />
      ))}
    </DataGrid>
  );
}
