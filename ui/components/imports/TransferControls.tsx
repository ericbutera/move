import TransferProgress from "./TransferProgress";
import type { useArchiveUpload } from "@/lib/useArchiveUpload";

type Transfer = ReturnType<typeof useArchiveUpload>;

function label(transfer: Transfer) {
  if (transfer.sending) return "Uploading history…";
  if (transfer.isPending) return "Starting import…";
  return "Import / resume history";
}

export default function TransferControls({
  transfer,
  disabled,
}: {
  transfer: Transfer;
  disabled: boolean;
}) {
  return (
    <>
      <button
        className="btn btn-primary self-start"
        type="submit"
        disabled={disabled || transfer.isPending}
      >
        {label(transfer)}
      </button>
      <TransferProgress
        progress={transfer.progress}
        sending={transfer.sending}
        error={transfer.error}
        pause={transfer.pause}
      />
    </>
  );
}
