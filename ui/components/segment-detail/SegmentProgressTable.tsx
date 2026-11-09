import type { ProgressPoint } from "@/lib/segmentProgress";
import DataGrid from "../ui/DataGrid";
import SegmentProgressRow from "./SegmentProgressRow";
type Props = { points: ProgressPoint[]; id: string; grain: string };
export default function SegmentProgressTable({ points, id, grain }: Props) {
  const periods: Record<string, string> = {
    year: "Year",
    month: "Month",
    week: "Week starting",
  };
  const columns =
    grain === "effort"
      ? ["Time", "Ride", "Date"]
      : [
          periods[grain] ?? "Period",
          "Fastest",
          grain === "year" ? "YoY" : "Previous",
          "Since first",
          "Ride",
          "Date",
        ];
  return (
    <DataGrid label="Segment progress efforts" columns={columns}>
      {points.map((point) => (
        <SegmentProgressRow
          key={point.effort_id}
          point={point}
          id={id}
          grain={grain}
        />
      ))}
    </DataGrid>
  );
}
