import { retryAvailable, type ActivityImport } from "@/lib/uploads/importApi";
import Duplicates from "./Duplicates";

const statusLabels: Record<string, string> = {
  processing: "Processing activity…",
  imported: "Import complete.",
  ignored: "Upload ignored. An existing activity matches this file.",
  failed: "Import failed. Upload a fresh file to try again.",
  cancelled: "Import cancelled. You can retry.",
  not_submitted: "Import has not started. You can retry.",
  unavailable: "Import status is unavailable.",
};
type Props = { result: ActivityImport; onRetry: () => void; retrying: boolean };

export default function ActivityImportResult({
  result,
  onRetry,
  retrying,
}: Props) {
  return (
    <div>
      <p role="status">
        {statusLabels[result.status] || "Import status is unavailable."}
      </p>
      {result.status === "ignored" && <Duplicates result={result} />}
      {retryAvailable(result) && (
        <button className="btn btn-sm" disabled={retrying} onClick={onRetry}>
          Retry import
        </button>
      )}
    </div>
  );
}
