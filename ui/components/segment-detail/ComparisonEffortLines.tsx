import { Line } from "recharts";
import { EFFORT_COLORS, type Attempt } from "@/lib/segmentDetail";
export default function ComparisonEffortLines({
  efforts,
}: {
  efforts: Attempt[];
}) {
  return (
    <>
      {efforts.map((effort, index) => (
        <Line
          key={effort.id}
          yAxisId="elapsed"
          type="linear"
          dataKey={effort.id}
          stroke={EFFORT_COLORS[index]}
          strokeWidth={2.4}
          dot={false}
          connectNulls={false}
          isAnimationActive={false}
        />
      ))}
    </>
  );
}
