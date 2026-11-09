import type {
  BackgroundPoint,
  BackgroundAxes,
} from "@/lib/progressPerformance";
type Props = {
  id: string;
  points: BackgroundPoint[];
  plot: BackgroundAxes["plot"];
};
export default function ProgressBackgroundDefinitions({
  id,
  points,
  plot,
}: Props) {
  return (
    <defs>
      <linearGradient
        id={id}
        gradientUnits="userSpaceOnUse"
        x1={plot.x}
        x2={plot.x + plot.width}
        y1={0}
        y2={0}
      >
        {points.map((point, index) => (
          <stop
            key={index}
            offset={Math.max(0, Math.min(1, (point.x - plot.x) / plot.width))}
            stopColor={point.color}
          />
        ))}
      </linearGradient>
      <clipPath id={id + "-clip"}>
        <rect x={plot.x} y={plot.y} width={plot.width} height={plot.height} />
      </clipPath>
    </defs>
  );
}
