import { expect, test, vi } from "vitest";
import { useHeatmapTileQuery } from "./useHeatmapTileQuery";
vi.mock("./useHeatmapEmphasis", () => ({
  useHeatmapEmphasis: () => ({ value: -50 }),
}));
vi.mock("./useDebouncedValue", () => ({
  useDebouncedValue: (value: number) => value,
}));
test("emphasis changes tile rendering without changing sport or date filters", () => {
  const query = new URLSearchParams(
    useHeatmapTileQuery("sport=ride&from=2026-01-01T00%3A00%3A00Z"),
  );
  expect(query.get("emphasis")).toBe("-50");
  expect(query.get("sport")).toBe("ride");
  expect(query.get("from")).toBe("2026-01-01T00:00:00Z");
});

test.each(["blue", "pink", "red-heat"] as const)(
  "only the density gradient changes the rendered palette: %s",
  (color) => {
    const query = new URLSearchParams(useHeatmapTileQuery("sport=ride", color));
    expect(query.get("palette")).toBe(color === "red-heat" ? "red-heat" : null);
    expect(query.get("sport")).toBe("ride");
    expect(query.get("emphasis")).toBe("-50");
  },
);
