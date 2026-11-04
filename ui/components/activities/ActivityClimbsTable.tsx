import ActivityClimbRow from "./ActivityClimbRow";
import type { ActivityClimb } from "@/lib/activityAnalysis";
import ActivityEmptyState from "./ActivityEmptyState";

export default function ActivityClimbsTable({
  climbs,
}: {
  climbs: ActivityClimb[];
}) {
  if (climbs.length === 0)
    return (
      <ActivityEmptyState>
        No climbs meet the size rules for this activity.
      </ActivityEmptyState>
    );
  return (
    <div className="overflow-x-auto rounded-box border border-base-300">
      <table className="table table-sm table-zebra" aria-label="Climbs">
        <thead>
          <tr className="h-10">
            <th>Climb</th>
            <th>Distance</th>
            <th>Ascent</th>
            <th>Grade</th>
          </tr>
        </thead>
        <tbody>
          {climbs.map((climb) => (
            <ActivityClimbRow key={climb.id} climb={climb} />
          ))}
        </tbody>
      </table>
    </div>
  );
}
