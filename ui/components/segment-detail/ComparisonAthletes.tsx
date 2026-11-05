import { comparePosition, type LiveRow } from "@/lib/segmentDetail";
import { useAuth } from "@/lib/auth";
import ComparisonAthleteRow from "./ComparisonAthleteRow";
type Props = { rows: LiveRow[]; remove: (id: string) => void };
export default function ComparisonAthletes({ rows, remove }: Props) {
  const { user } = useAuth();
  return (
    <div className="overflow-x-auto">
      <table className="w-full text-sm" aria-label="Live comparison athletes">
        <thead>
          <tr className="text-xs font-semibold uppercase tracking-wider text-base-content/55">
            <th colSpan={2} className="px-3 py-3 text-left">
              Athletes
            </th>
            <th className="px-2 text-right">Gap</th>
            <th className="px-2 text-right">Speed</th>
            <th className="px-2 text-right">HR</th>
            <th>
              <span className="sr-only">Remove</span>
            </th>
          </tr>
        </thead>
        <tbody>
          {[...rows].sort(comparePosition).map((row) => (
            <ComparisonAthleteRow
              key={row.effort.id}
              row={row}
              rider={user?.name || "You"}
              remove={remove}
            />
          ))}
        </tbody>
      </table>
      {rows.length === 0 && (
        <p className="p-4 text-sm text-base-content/70">
          Select attempts above to compare.
        </p>
      )}
    </div>
  );
}
