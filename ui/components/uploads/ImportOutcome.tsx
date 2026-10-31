import type { ImportResult } from "@/lib/activities/types";
import DuplicateNotice from "./DuplicateNotice";

const statusLabels: Record<string, string> = {
  processing: "Processing activity…",
  imported: "Import complete.",
  ignored: "Upload ignored. An existing activity matches this file.",
  failed: "Import failed. You can retry.",
  cancelled: "Import cancelled. You can retry.",
  not_submitted: "Import has not started. You can retry.",
  unavailable: "Import status is unavailable.",
};
type Props = { result: ImportResult; onRetry: () => void };

export default function ImportOutcome({ result, onRetry }: Props) {
  return (
    <div>
      <p role="status">
        {statusLabels[result.status] || "Import status is unavailable."}
      </p>
      {result.status === "ignored" && <DuplicateNotice result={result} />}
      {["failed", "cancelled", "not_submitted"].includes(result.status) && (
        <button className="btn btn-sm" onClick={onRetry}>
          Retry import
        </button>
      )}
    </div>
  );
}
