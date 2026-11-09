"use client";
import { useState } from "react";
import type { TransferEntry } from "./segmentTransfer";
export function useSegmentTransferSelection(kind: "export" | "import") {
  const [owner, setOwner] = useState("");
  const [entries, setEntries] = useState<TransferEntry[]>([]);
  const [selected, setSelected] = useState(new Set<number>());
  function replaceEntries(next: TransferEntry[]) {
    setEntries(next);
    setSelected(new Set());
  }
  function changeOwner(value: string) {
    setOwner(value);
    if (kind === "export") replaceEntries([]);
  }
  function toggle(index: number) {
    setSelected((current) => {
      const next = new Set(current);
      if (next.has(index)) next.delete(index);
      else next.add(index);
      return next;
    });
  }
  return {
    owner,
    entries,
    selected,
    replaceEntries,
    changeOwner,
    toggle,
    selectAll: () => setSelected(new Set(entries.map((_, index) => index))),
    clearSelection: () => setSelected(new Set()),
  };
}
