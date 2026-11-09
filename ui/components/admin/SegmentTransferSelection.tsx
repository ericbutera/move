import type { TransferPanel } from "@/lib/useSegmentTransferPanel";
import SegmentRegenerationAction from "./SegmentRegenerationAction";

export default function SegmentTransferSelection({
  panel,
}: {
  panel: TransferPanel;
}) {
  return (
    <fieldset disabled={panel.pending} className="mb-4 flex flex-wrap gap-2">
      <div className="join">
        <button
          type="button"
          className="btn btn-sm join-item"
          disabled={!panel.entries.length}
          onClick={panel.selectAll}
        >
          Select all ({panel.entries.length})
        </button>
        <button
          type="button"
          className="btn btn-sm join-item"
          disabled={!panel.selected.size}
          onClick={panel.clearSelection}
        >
          Clear selection
        </button>
      </div>
      {panel.kind === "export" && (
        <SegmentRegenerationAction
          count={panel.selected.size}
          disabled={!panel.owner || panel.pending}
          onRegenerate={panel.regenerate}
        />
      )}
    </fieldset>
  );
}
