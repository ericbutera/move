import { formatDateTime } from "@/lib/dateFormatting";
import type { ProgressPoint } from "@/lib/segmentProgress";
const percentileFormat = new Intl.NumberFormat("en-US", {
  maximumFractionDigits: 1,
});
export default function SegmentProgressTooltipLabel({
  point,
}: {
  point: ProgressPoint;
}) {
  return (
    <span className="block space-y-1">
      <span className="block">{formatDateTime(point.started_at)}</span>
      {point.percentile !== null && (
        <span className="block text-sm">
          Percentile: {percentileFormat.format(point.percentile)}
        </span>
      )}
    </span>
  );
}
