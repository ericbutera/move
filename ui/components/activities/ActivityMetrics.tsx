import MetricCard from "../ui/MetricCard";

const labels = [
  "Distance",
  "Average speed",
  "Elevation gain",
  "Moving time",
  "Average heart rate",
];

export default function ActivityMetrics() {
  return (
    <div
      className="mt-3 grid gap-2 sm:grid-cols-2 xl:grid-cols-5"
      aria-label="Activity metrics unavailable"
    >
      {labels.map((label) => (
        <MetricCard key={label} label={label} value="--" />
      ))}
    </div>
  );
}
