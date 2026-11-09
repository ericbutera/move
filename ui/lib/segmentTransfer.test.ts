import { expect, test, vi } from "vitest";
import {
  importEntries,
  parseCollection,
  selectedEntries,
  type TransferEntry,
} from "./segmentTransfer";
const entry: TransferEntry = {
  title: "Creek",
  mode: "dh",
  points: [
    { latitude: 42, longitude: -83, elevation: null },
    { latitude: 42.1, longitude: -83.1, elevation: 175 },
  ],
};
test("opens a portable file and preserves route metadata", () => {
  expect(
    parseCollection(
      JSON.stringify({ format: "segment-collection", segments: [entry] }),
    ),
  ).toEqual([entry]);
  expect(() => parseCollection('{"format":"other","segments":[]}')).toThrow(
    "Bike or Move",
  );
});
test("selected entries span the whole collection", () => {
  const entries = Array.from({ length: 42 }, (_, index) => ({
    ...entry,
    title: String(index),
  }));
  expect(
    selectedEntries(entries, new Set([0, 21, 41])).map((value) => value.title),
  ).toEqual(["0", "21", "41"]);
});
test("imports all entries, reports duplicates, and continues after a failed entry", async () => {
  const save = vi
    .fn()
    .mockResolvedValueOnce("imported")
    .mockResolvedValueOnce("skipped")
    .mockRejectedValueOnce(new Error("Offline"))
    .mockResolvedValueOnce("imported");
  const progress = vi.fn();
  const result = await importEntries(
    [entry, entry, entry, entry],
    save,
    progress,
  );
  expect(result).toEqual({
    imported: 2,
    skipped: 1,
    failed: ["Creek: Offline"],
  });
  expect(save).toHaveBeenCalledTimes(4);
  expect(progress).toHaveBeenCalledTimes(4);
});

import { createElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import SegmentTransferControls from "../components/admin/SegmentTransferControls";
import type { TransferPanel } from "./useSegmentTransferPanel";

test("import controls require a destination and offer selected or all entries", () => {
  const panel = {
    kind: "import",
    pending: false,
    owner: "",
    entries: [entry],
    selected: new Set([0]),
    users: {
      data: [{ id: "destination", label: "Rider (rider@example.test)" }],
    },
  } as unknown as TransferPanel;
  const empty = renderToStaticMarkup(
    createElement(SegmentTransferControls, { panel }),
  );
  expect(empty).toContain("Destination user");
  expect(empty).toContain("Import selected (1)");
  expect(empty).toContain("Import all (1)");
  expect(empty.match(/disabled=""/g)).toHaveLength(2);
  const ready = renderToStaticMarkup(
    createElement(SegmentTransferControls, {
      panel: { ...panel, owner: "destination" },
    }),
  );
  expect(ready).not.toContain('disabled=""');
});
