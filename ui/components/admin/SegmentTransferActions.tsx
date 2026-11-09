"use client";
import type { TransferPanel } from "@/lib/useSegmentTransferPanel";
export default function SegmentTransferActions({
  panel,
}: {
  panel: TransferPanel;
}) {
  const verb = panel.kind === "export" ? "Export" : "Import";
  return (
    <div className="join">
      <button
        type="button"
        className="btn btn-sm join-item"
        disabled={!panel.owner || !panel.selected.size}
        onClick={() => panel.action(false)}
      >
        {verb} selected ({panel.selected.size})
      </button>
      <button
        type="button"
        className="btn btn-sm join-item"
        disabled={!panel.owner || !panel.entries.length}
        onClick={() => panel.action(true)}
      >
        {verb} all ({panel.entries.length})
      </button>
    </div>
  );
}
