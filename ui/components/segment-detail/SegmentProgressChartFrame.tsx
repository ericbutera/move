import type { ProgressPage, ProgressPoint } from "@/lib/segmentProgress";
import SegmentProgressChart from "./SegmentProgressChart";
import SegmentProgressStatus from "./SegmentProgressStatus";
export default function SegmentProgressChartFrame({
  data,
  points,
}: {
  data?: ProgressPage;
  points: ProgressPoint[];
}) {
  return (
    <div className="h-80 w-full min-w-0">
      {data?.calculated_at && points.length ? (
        <SegmentProgressChart points={points} range={data.range} />
      ) : (
        <div className="grid h-full place-items-center">
          <SegmentProgressStatus data={data} />
        </div>
      )}
    </div>
  );
}
