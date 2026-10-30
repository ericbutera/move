import type { ImportResult } from "@/lib/activities/types";
import DuplicateReview from "./DuplicateReview";

const statusLabels: Record<string, string> = {
  processing: "Processing recording…",
  imported: "Activity imported.",
  rejected_duplicate: "Duplicate review required.",
  failed: "Import failed. You can retry.",
  cancelled: "Import cancelled. You can retry.",
  not_submitted: "Import has not started. You can retry.",
  unavailable: "Import status is unavailable.",
};
type Props = { result: ImportResult; onRetry: () => void; onAllow: () => void };

export default function ImportOutcome({ result, onRetry, onAllow }: Props) {
  return (
    <div>
      <p role="status">
        {statusLabels[result.status] || "Import status is unavailable."}
      </p>
      {result.status === "rejected_duplicate" && (
        <DuplicateReview result={result} onAllow={onAllow} />
      )}
      {["failed", "cancelled", "not_submitted"].includes(result.status) && (
        <button className="btn btn-sm" onClick={onRetry}>
          Retry import
        </button>
      )}
    </div>
  );
}
