"use client";
import { useSegmentTransferPanel } from "@/lib/useSegmentTransferPanel";
import ListCard from "../ui/ListCard";
import SegmentTransferControls from "./SegmentTransferControls";
import SegmentTransferTable from "./SegmentTransferTable";
import SegmentRegenerationStatus from "./SegmentRegenerationStatus";
import SegmentTransferSelection from "./SegmentTransferSelection";
export default function SegmentTransferPanel({
  kind,
}: {
  kind: "export" | "import";
}) {
  const panel = useSegmentTransferPanel(kind);
  return (
    <ListCard title={kind === "export" ? "Saved segments" : "Import segments"}>
      <SegmentTransferControls panel={panel} />
      <SegmentTransferSelection panel={panel} />
      {kind === "export" && (
        <SegmentRegenerationStatus
          data={panel.regeneration.data}
          error={panel.regeneration.error}
        />
      )}
      {panel.error && (
        <p role="alert" className="text-error">
          {panel.error}
        </p>
      )}
      {panel.result && (
        <p role="status">
          {panel.result.imported} imported · {panel.result.skipped} skipped ·{" "}
          {panel.result.failed.length} failed
        </p>
      )}
      {panel.result?.failed.map((message, index) => (
        <p className="text-error" key={index}>
          {message}
        </p>
      ))}
      <SegmentTransferTable panel={panel} />
    </ListCard>
  );
}
