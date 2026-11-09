import { downloadFile } from "./downloadFile";
import type { components } from "./openapi";
export type TransferPoint = components["schemas"]["TransferPoint"];
export type TransferEntry = components["schemas"]["TransferEntry"];
export type SegmentCollection = {
  format: "segment-collection";
  segments: TransferEntry[];
};
export type TransferUser = { id: string; label: string };
export type TransferResult = {
  imported: number;
  skipped: number;
  failed: string[];
};

function isEntry(value: unknown): value is TransferEntry {
  if (!value || typeof value !== "object") return false;
  const entry = value as Partial<TransferEntry>;
  return (
    typeof entry.title === "string" &&
    (entry.mode === "xc" || entry.mode === "dh") &&
    Array.isArray(entry.points)
  );
}
export function parseCollection(text: string): TransferEntry[] {
  const value: unknown = JSON.parse(text);
  if (!value || typeof value !== "object")
    throw new Error("Choose a segment collection file.");
  const collection = value as Partial<SegmentCollection>;
  if (
    collection.format !== "segment-collection" ||
    !Array.isArray(collection.segments)
  )
    throw new Error(
      "Choose a segment collection file exported by Bike or Move.",
    );
  if (!collection.segments.every(isEntry))
    throw new Error("The file contains an invalid segment entry.");
  return collection.segments;
}
export function selectedEntries(
  entries: TransferEntry[],
  selected: Set<number>,
) {
  return entries.filter((_, index) => selected.has(index));
}
export function downloadCollection(entries: TransferEntry[]) {
  const blob = new Blob(
    [JSON.stringify({ format: "segment-collection", segments: entries })],
    { type: "application/json" },
  );
  downloadFile("segments.json", blob);
}
export async function importEntries(
  entries: TransferEntry[],
  save: (entry: TransferEntry) => Promise<string>,
  progress: (result: TransferResult) => void,
) {
  const result: TransferResult = { imported: 0, skipped: 0, failed: [] };
  for (const entry of entries) {
    try {
      const status = await save(entry);
      if (status === "skipped") result.skipped += 1;
      else result.imported += 1;
    } catch (error) {
      const message = error instanceof Error ? error.message : "Import failed";
      result.failed.push(entry.title + ": " + message);
    }
    progress({ ...result, failed: [...result.failed] });
  }
  return result;
}
