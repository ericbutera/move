import ActivitySessionRow from "./ActivitySessionRow";
import type { ActivitySession } from "@/lib/activityAnalysis";

export default function ActivitySessionsTable({
  sessions,
}: {
  sessions: ActivitySession[];
}) {
  return (
    <div className="overflow-x-auto">
      <table
        className="table table-sm table-zebra"
        aria-label="Activity sessions"
      >
        <thead>
          <tr>
            <th scope="col">Session</th>
            <th scope="col">Sport</th>
            <th scope="col">Time</th>
            <th scope="col">Distance</th>
            <th scope="col">Avg heart rate</th>
          </tr>
        </thead>
        <tbody>
          {sessions.map((session) => (
            <ActivitySessionRow key={session.session_index} session={session} />
          ))}
        </tbody>
      </table>
    </div>
  );
}
