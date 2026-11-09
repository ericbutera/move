"use client";
import SegmentTransferPanel from "./SegmentTransferPanel";
export default function SegmentTransfer() {
  return (
    <div className="grid min-w-0 gap-6">
      <SegmentTransferPanel kind="export" />
      <SegmentTransferPanel kind="import" />
    </div>
  );
}
