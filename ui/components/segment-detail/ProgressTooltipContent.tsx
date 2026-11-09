import type { ComponentProps } from "react";
import { DefaultTooltipContent } from "recharts";
import type { ProgressPoint } from "@/lib/segmentProgress";
type Props = ComponentProps<typeof DefaultTooltipContent> & {
  active?: boolean;
};
export default function ProgressTooltipContent({ active, ...props }: Props) {
  if (!active) return null;
  const point = props.payload?.[0]?.payload as ProgressPoint | undefined;
  return point ? (
    <DefaultTooltipContent {...props} label={point.started_at} />
  ) : null;
}
