import { formatDateTime } from "@/lib/dateFormatting";
import {
  PROGRESS_RANGES,
  type ProgressPage,
  type ProgressRange,
} from "@/lib/segmentProgress";
export default function SegmentProgressPeriodLabel({
  data,
  range,
}: {
  data?: ProgressPage;
  range: ProgressRange;
}) {
  return (
    <span
      className="join-item flex h-8 w-64 min-w-0 flex-1 items-center justify-center border border-base-300 bg-base-100 px-2 text-center text-xs"
      aria-live="polite"
    >
      {data?.from
        ? `${formatDateTime(data.from)} – ${formatDateTime(data.through)}`
        : PROGRESS_RANGES.find((item) => item.value === range)?.label}
    </span>
  );
}
