import { useId } from "react";
import {
  Curve,
  DefaultZIndexes,
  usePlotArea,
  useXAxisScale,
  useYAxisScale,
  ZIndexLayer,
} from "recharts";
import { backgroundPoints, type PlotPoint } from "@/lib/progressPerformance";
import ProgressBackgroundDefinitions from "./ProgressBackgroundDefinitions";
export default function ProgressPerformanceBackground({
  data,
}: {
  data: PlotPoint[];
}) {
  const id = "progress-background-" + useId().replaceAll(":", "");
  const plot = usePlotArea(),
    x = useXAxisScale(),
    y = useYAxisScale();
  if (!plot || !x || !y) return null;
  const points = backgroundPoints(data, { x, y, plot });
  if (!points.length) return null;
  const color = `url(#${id})`;
  return (
    <ZIndexLayer zIndex={DefaultZIndexes.area}>
      <ProgressBackgroundDefinitions id={id} points={points} plot={plot} />
      <g pointerEvents="none" clipPath={`url(#${id}-clip)`}>
        <Curve
          className="progress-background-fill"
          points={points}
          baseLine={plot.y + plot.height}
          layout="horizontal"
          fill={color}
          fillOpacity={0.2}
          stroke="none"
        />
        <Curve
          className="progress-background-line"
          points={points}
          fill="none"
          stroke={color}
          strokeWidth={2}
          strokeOpacity={0.8}
        />
      </g>
    </ZIndexLayer>
  );
}
