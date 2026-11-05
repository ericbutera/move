import type { components } from "@/lib/openapi";
import DataGrid from "../ui/DataGrid";
import SegmentYearlyChart from "./SegmentYearlyChart";
import SegmentYearlyRow from "./SegmentYearlyRow";
type Props = {
  data: components["schemas"]["SegmentYearlyPage"];
  segmentID: string;
};
export default function SegmentYearlyResults({ data, segmentID }: Props) {
  if (!data.calculated_at)
    return <p role="status">Yearly bests are awaiting calculation.</p>;
  if (!data.total) return <p>No dated, timed attempts are available yet.</p>;
  return (
    <>
      <SegmentYearlyChart years={data.years} />
      <DataGrid
        label="Yearly best attempts"
        columns={[
          "Year",
          "Best",
          "Previous recorded year",
          "First recorded year",
          "Activity",
        ]}
      >
        {data.years.map((best) => (
          <SegmentYearlyRow key={best.year} best={best} segmentID={segmentID} />
        ))}
      </DataGrid>
    </>
  );
}
