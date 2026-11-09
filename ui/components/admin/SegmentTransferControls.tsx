"use client";
import type { TransferPanel } from "@/lib/useSegmentTransferPanel";
import SegmentTransferUser from "./SegmentTransferUser";
import SegmentTransferFile from "./SegmentTransferFile";
import SegmentTransferActions from "./SegmentTransferActions";
export default function SegmentTransferControls({
  panel,
}: {
  panel: TransferPanel;
}) {
  return (
    <fieldset
      disabled={panel.pending}
      className="mb-4 flex flex-wrap items-end gap-3"
    >
      <SegmentTransferUser panel={panel} />
      {panel.kind === "export" ? (
        <button
          type="button"
          className="btn btn-sm"
          disabled={!panel.owner}
          onClick={() => void panel.load()}
        >
          Load segments
        </button>
      ) : (
        <SegmentTransferFile panel={panel} />
      )}
      <SegmentTransferActions panel={panel} />
      {panel.pending && (
        <span
          role="status"
          className="loading loading-spinner loading-sm"
          aria-label="Transferring segments"
        />
      )}
    </fieldset>
  );
}
