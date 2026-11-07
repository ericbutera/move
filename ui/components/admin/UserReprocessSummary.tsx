import type { components } from "@/lib/openapi";
import { formatDateTime } from "@/lib/dateFormatting";
import UserReprocessErrors from "./UserReprocessErrors";
type Summary = components["schemas"]["UserReprocessSummary"];
export default function UserReprocessSummary({
  summary,
}: {
  summary: Summary;
}) {
  const { scope, result } = summary;
  const counts = {
    Activities: scope.total,
    Completed: result.processed,
    Failed: result.failed,
    Skipped: result.skipped,
  };
  return (
    <div className="space-y-3">
      <p className="text-sm">
        Includes activities saved by {formatDateTime(scope.before)}. Requested
        by {scope.requested_by}.
      </p>
      <dl className="grid grid-cols-2 gap-3 sm:grid-cols-4">
        {Object.entries(counts).map(([label, value]) => (
          <div key={label}>
            <dt>{label}</dt>
            <dd>{value}</dd>
          </div>
        ))}
      </dl>
      {result.phase === "publishing" && (
        <p>Updating fitness and achievements…</p>
      )}
      {result.skipped > 0 && (
        <p>Skipped activities were deleted or changed during the run.</p>
      )}
      <UserReprocessErrors errors={result.errors} />
    </div>
  );
}
