import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { useHeatmapFilters } from "./useHeatmapFilters";
const mocks = vi.hoisted(() => ({ query: vi.fn(), replace: vi.fn() }));
vi.mock("./useApi", () => ({ useApi: () => ({ useQuery: mocks.query }) }));
vi.mock("next/navigation", () => ({
  usePathname: () => "/maps",
  useSearchParams: () =>
    new URLSearchParams("sport=ride&lng=-85&lat=45&zoom=10"),
  useRouter: () => ({ replace: mocks.replace }),
}));
beforeEach(() => {
  vi.clearAllMocks();
  vi.stubGlobal("window", {
    location: { search: "sport=ride&lng=-85&lat=45&zoom=10" },
  });
});
afterEach(() => vi.unstubAllGlobals());
test("heatmap follows preparation and refreshes completed saved tiles", () => {
  useHeatmapFilters();
  const interval = mocks.query.mock.calls[0][3].refetchInterval;
  expect(interval({ state: { status: "success", data: { pending: 2 } } })).toBe(
    5000,
  );
  expect(interval({ state: { status: "success", data: { pending: 0 } } })).toBe(
    30000,
  );
  expect(interval({ state: { status: "error" } })).toBe(false);
});
test("filter changes preserve the settled camera", () => {
  useHeatmapFilters().set("sport", "gravel_ride");
  expect(mocks.replace).toHaveBeenCalledWith(
    "/maps?sport=gravel_ride&lng=-85&lat=45&zoom=10",
    { scroll: false },
  );
});

test("date presets change both bounds in one navigation and preserve sport and camera", () => {
  useHeatmapFilters().update({
    from: "2026-01-01T00:00:00Z",
    to: "2026-11-06T00:00:00Z",
  });
  expect(mocks.replace).toHaveBeenCalledOnce();
  const url = new URL(mocks.replace.mock.calls[0][0], "https://move.test");
  expect(Object.fromEntries(url.searchParams)).toEqual({
    sport: "ride",
    lng: "-85",
    lat: "45",
    zoom: "10",
    from: "2026-01-01T00:00:00Z",
    to: "2026-11-06T00:00:00Z",
  });
});

test("new filters retain completed metadata while the next read loads", () => {
  useHeatmapFilters();
  const previous = { count: 12, pending: 0 };
  expect(mocks.query.mock.calls[0][3].placeholderData(previous)).toBe(previous);
});

test("filter clicks keep a camera settled after the hook rendered", () => {
  const state = useHeatmapFilters();
  window.location.search = "?sport=ride&lng=-90&lat=40&zoom=8";
  state.set("sport", "gravel_ride");
  expect(mocks.replace).toHaveBeenCalledWith(
    "/maps?sport=gravel_ride&lng=-90&lat=40&zoom=8",
    { scroll: false },
  );
});
