import type { components } from "@/lib/openapi";
import DataGrid from "../ui/DataGrid";
import SegmentYearlyChart from "./SegmentYearlyChart";
import SegmentYearlyRow from "./SegmentYearlyRow";
import { yearlyProgressSummary } from "@/lib/segmentYearly";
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
      <p className="max-w-3xl text-sm leading-6 text-base-content/70">
        {yearlyProgressSummary(data)}
      </p>
      <DataGrid
        label="Yearly best attempts"
        columns={["Year", "Fastest", "YoY", "Since first", "Ride", "Date"]}
      >
        {data.years.map((best) => (
          <SegmentYearlyRow key={best.year} best={best} segmentID={segmentID} />
        ))}
      </DataGrid>
    </>
  );
}
