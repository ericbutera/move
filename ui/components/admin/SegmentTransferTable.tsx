"use client";
import { useState } from "react";
import type { TransferPanel } from "@/lib/useSegmentTransferPanel";
import type { TransferEntry } from "@/lib/segmentTransfer";
import GenericDataGrid from "../ui/GenericDataGrid";
import Pagination from "../ui/Pagination";
type Row = { entry: TransferEntry; index: number };
function columns(panel: TransferPanel) {
  return [
    {
      key: "selected",
      header: "Select",
      render: (row: Row) => (
        <input
          type="checkbox"
          className="checkbox checkbox-sm"
          aria-label={"Select " + row.entry.title}
          checked={panel.selected.has(row.index)}
          disabled={panel.pending}
          onChange={() => panel.toggle(row.index)}
        />
      ),
    },
    { key: "title", header: "Segment", render: (row: Row) => row.entry.title },
    {
      key: "mode",
      header: "Mode",
      render: (row: Row) => row.entry.mode.toUpperCase(),
    },
    {
      key: "points",
      header: "Route points",
      render: (row: Row) => row.entry.points?.length ?? 0,
    },
  ];
}
type Props = { panel: TransferPanel };
export default function SegmentTransferTable({ panel }: Props) {
  const [page, setPage] = useState(1);
  const currentPage = Math.min(
    page,
    Math.max(1, Math.ceil(panel.entries.length / 20)),
  );
  const rows = panel.entries
    .slice((currentPage - 1) * 20, currentPage * 20)
    .map((entry, index) => ({ entry, index: (currentPage - 1) * 20 + index }));
  return (
    <>
      <GenericDataGrid
        label={panel.kind + " segments"}
        rows={rows}
        columns={columns(panel)}
        rowKey={(row) => String(row.index)}
        emptyMessage="No segments loaded."
      />
      <Pagination
        page={currentPage}
        perPage={20}
        total={panel.entries.length}
        disabled={panel.pending}
        onPageChange={setPage}
      />
    </>
  );
}
