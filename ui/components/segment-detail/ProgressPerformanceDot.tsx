import type { ComponentProps } from "react";
import { Dot } from "recharts";
import type { ProgressPoint } from "@/lib/segmentProgress";
import { performanceColor } from "@/lib/progressPerformance";
type Props = ComponentProps<typeof Dot> & { payload?: ProgressPoint };
export default function ProgressPerformanceDot({ payload, ...shape }: Props) {
  if (shape.cx === undefined || shape.cy === undefined) return null;
  return (
    <Dot
      {...shape}
      className="progress-performance-dot"
      r={shape.r ?? 3.5}
      data-effort-id={payload?.effort_id}
      pointerEvents="all"
      fill={performanceColor(payload?.percentile ?? null)}
      stroke="var(--color-base-100)"
      strokeWidth={1}
    />
  );
}
