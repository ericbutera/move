import {
  formatDistance,
  formatDuration,
  formatHeartRate,
  formatSpeed,
} from "@/lib/activityFormatting";
import type { ActivityLap } from "@/lib/activityAnalysis";

export default function ActivityLapRow({ lap }: { lap: ActivityLap }) {
  return (
    <tr>
      <th scope="row">{lap.lap_index + 1}</th>
      <td>{lap.title}</td>
      <td className="whitespace-nowrap tabular-nums">
        {formatDuration(lap.duration_seconds)}
      </td>
      <td className="whitespace-nowrap tabular-nums">
        {formatDistance(lap.distance_m)}
      </td>
      <td className="whitespace-nowrap tabular-nums">
        {formatSpeed(lap.average_speed_mps)}
      </td>
      <td className="whitespace-nowrap tabular-nums">
        {formatHeartRate(lap.average_heart_rate_bpm)}
      </td>
      <td className="whitespace-nowrap tabular-nums">
        {formatHeartRate(lap.max_heart_rate_bpm)}
      </td>
    </tr>
  );
}
