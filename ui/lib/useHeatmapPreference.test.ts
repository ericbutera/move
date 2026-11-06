import { afterEach, expect, test, vi } from "vitest";
import { useHeatmapPreference } from "./useHeatmapPreference";
import { parseHeatmapEmphasis } from "./heatmapEmphasis";
vi.mock("react", () => ({
  useState: (value: number) => [value, vi.fn()],
  useSyncExternalStore: (_subscribe: unknown, snapshot: () => number) =>
    snapshot(),
}));
afterEach(() => vi.unstubAllGlobals());
test("heatmap preferences share persisted changes across consumers", () => {
  const storage = new Map<string, string>();
  vi.stubGlobal("window", new EventTarget());
  vi.stubGlobal("localStorage", {
    getItem: (key: string) => storage.get(key) ?? null,
    setItem: (key: string, value: string) => storage.set(key, value),
  });
  const initial = useHeatmapPreference("emphasis", parseHeatmapEmphasis, 100);
  expect(initial.value).toBe(100);
  initial.setValue(-50);
  expect(storage.get("emphasis")).toBe("-50");
  expect(
    useHeatmapPreference("emphasis", parseHeatmapEmphasis, 100).value,
  ).toBe(-50);
});
