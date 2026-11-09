"use client";
import type { TransferPanel } from "@/lib/useSegmentTransferPanel";
export default function SegmentTransferFile({
  panel,
}: {
  panel: TransferPanel;
}) {
  return (
    <label className="form-control">
      <span className="label-text mb-1">Segment collection</span>
      <input
        type="file"
        accept=".json,application/json"
        className="file-input file-input-bordered file-input-sm"
        onChange={(event) => {
          const file = event.target.files?.[0];
          if (file) void panel.openFile(file);
          event.target.value = "";
        }}
      />
    </label>
  );
}
