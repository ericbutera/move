import type { useUploadStatus } from "@/lib/uploads/useUploadStatus";
import RetryNotice from "../ui/RetryNotice";
import ImportOutcome from "./ImportOutcome";

type Props = {
  processing: ReturnType<typeof useUploadStatus>;
  onRetry: () => void;
  onAllow: () => void;
};

export default function ImportProgress({
  processing,
  onRetry,
  onAllow,
}: Props) {
  const { action, status } = processing;
  if (action.isPending) return <p role="status">Updating upload…</p>;
  if (action.isError)
    return (
      <RetryNotice onRetry={onRetry}>Could not update upload.</RetryNotice>
    );
  return (
    <div aria-live="polite">
      {status.isFetching && !status.data && <p>Checking processing status…</p>}
      {status.isError && (
        <RetryNotice onRetry={() => void status.refetch()} label="Retry status">
          Could not check processing status.
        </RetryNotice>
      )}
      {status.data && (
        <ImportOutcome
          result={status.data}
          onRetry={onRetry}
          onAllow={onAllow}
        />
      )}
    </div>
  );
}
