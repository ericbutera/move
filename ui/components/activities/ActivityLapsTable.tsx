import ActivityLapRow from "./ActivityLapRow";
import type { ActivityLap } from "@/lib/activityAnalysis";

export default function ActivityLapsTable({ laps }: { laps: ActivityLap[] }) {
  return (
    <div className="overflow-x-auto">
      <table className="table table-sm table-zebra" aria-label="Lap splits">
        <thead>
          <tr>
            <th scope="col">Lap</th>
            <th scope="col">Name</th>
            <th scope="col">Elapsed time</th>
            <th scope="col">Timer time</th>
            <th scope="col">Distance</th>
            <th scope="col">Avg speed</th>
            <th scope="col">Max speed</th>
            <th scope="col">Avg heart rate</th>
            <th scope="col">Max heart rate</th>
            <th scope="col">Avg cadence</th>
            <th scope="col">Max cadence</th>
            <th scope="col">Avg power</th>
            <th scope="col">Max power</th>
            <th scope="col">Calories</th>
          </tr>
        </thead>
        <tbody>
          {laps.map((lap) => (
            <ActivityLapRow key={`${lap.lap_index}-${lap.title}`} lap={lap} />
          ))}
        </tbody>
      </table>
    </div>
  );
}
