import { XAxis, YAxis, ZAxis } from "recharts";
import { progressTick } from "@/lib/segmentProgress";
import { progressTimeAxis } from "./progressChartOptions";
export function progressChartAxes(range: string) {
  return [
    <XAxis
      key="date"
      dataKey="position"
      name="Date"
      type="number"
      scale="time"
      domain={["dataMin", "dataMax"]}
      tickFormatter={(value) => progressTick(Number(value), range)}
    />,
    <YAxis
      key="time"
      dataKey="duration_seconds"
      name="Time"
      type="number"
      {...progressTimeAxis}
    />,
    <ZAxis key="size" range={[36, 36]} />,
  ];
}
