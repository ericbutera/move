import { expect, test, vi } from "vitest";
import type { TransferEntry } from "./segmentTransfer";
import { selectedEntries } from "./segmentTransfer";
import { useSegmentTransferSelection } from "./useSegmentTransferSelection";

const state = vi.hoisted(() => ({ values: [] as unknown[], cursor: 0 }));
vi.mock("react", () => ({
  useState: (initial: unknown) => {
    const index = state.cursor;
    state.cursor = (state.cursor + 1) % 3;
    if (state.values[index] === undefined) state.values[index] = initial;
    return [
      state.values[index],
      (next: unknown) => {
        state.values[index] =
          typeof next === "function" ? next(state.values[index]) : next;
      },
    ];
  },
}));

function useSelection() {
  return useSegmentTransferSelection("export");
}

test("select all spans pagination and changing users clears the exact selection", () => {
  state.values = [];
  const entries: TransferEntry[] = Array.from({ length: 45 }, (_, index) => ({
    key: String(index),
    title: `Segment ${index}`,
    mode: "xc",
    points: [],
  }));
  useSelection().changeOwner("first");
  useSelection().replaceEntries(entries);
  useSelection().selectAll();
  expect(
    selectedEntries(useSelection().entries, useSelection().selected),
  ).toEqual(entries);
  useSelection().toggle(24);
  expect(useSelection().selected.size).toBe(44);
  expect(useSelection().selected.has(24)).toBe(false);
  useSelection().clearSelection();
  expect(useSelection().selected.size).toBe(0);
  useSelection().selectAll();
  useSelection().changeOwner("second");
  expect(useSelection().owner).toBe("second");
  expect(useSelection().entries).toEqual([]);
  expect(useSelection().selected.size).toBe(0);
});
