import ActivitySignalToggle from "./ActivitySignalToggle";
import type { SignalKey, SignalSeries } from "@/lib/activitySignals";

type Props = {
  id: string;
  series: SignalSeries[];
  visible: SignalKey[];
  onToggle: (key: SignalKey) => void;
};

export default function ActivitySignalControls(props: Props) {
  return (
    <div className="grid gap-2 sm:grid-cols-2 xl:grid-cols-4">
      {props.series.map((series) => (
        <ActivitySignalToggle
          key={series.key}
          series={series}
          selected={props.visible.includes(series.key)}
          summaryId={props.id}
          onToggle={() => props.onToggle(series.key)}
        />
      ))}
    </div>
  );
}
