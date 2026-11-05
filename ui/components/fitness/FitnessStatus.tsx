import { handleApiError } from "@/lib/apiErrors";
import { formatDateTime } from "@/lib/dateFormatting";
import type { components } from "@/lib/openapi";

type Props = {
  loading: boolean;
  failed: boolean;
  error?: unknown;
  history?: components["schemas"]["FitnessHistory"];
};

const FAILED_MESSAGE =
  "Fitness history could not be updated. Please try again.";

function failureMessage(error: unknown) {
  return error
    ? (handleApiError(error).message ?? FAILED_MESSAGE)
    : FAILED_MESSAGE;
}

export default function FitnessStatus({
  loading,
  failed,
  history,
  error,
}: Props) {
  if (loading) return <p role="status">Loading fitness history…</p>;
  if (failed) return <p role="alert">{failureMessage(error)}</p>;
  if (history?.last_error) return <p role="alert">{history.last_error}</p>;
  if (history?.pending)
    return (
      <p role="status">
        History has changed and is awaiting an update. You can rebuild it now.
      </p>
    );
  if (!history?.points.length)
    return (
      <p>
        No saved fitness history yet. Rebuild history to include your cycling
        activities.
      </p>
    );
  return (
    <p className="text-sm text-base-content/70">
      Saved through {formatDateTime(history.through_day)} (UTC).
    </p>
  );
}
