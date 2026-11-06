import { afterEach, beforeEach, expect, test, vi } from "vitest";
import toast from "react-hot-toast";
import { useHeatmapFilters } from "./useHeatmapFilters";
const mocks = vi.hoisted(() => ({
  query: vi.fn(),
  replace: vi.fn(),
  refetch: vi.fn(),
}));
vi.mock("react-hot-toast", () => ({ default: { success: vi.fn() } }));
vi.mock("./useApi", () => ({ useApi: () => ({ useQuery: mocks.query }) }));
vi.mock("next/navigation", () => ({
  usePathname: () => "/maps",
  useSearchParams: () =>
    new URLSearchParams("sport=ride&lng=-85&lat=45&zoom=10"),
  useRouter: () => ({ replace: mocks.replace }),
}));
beforeEach(() => {
  vi.clearAllMocks();
  mocks.query.mockReturnValue({ refetch: mocks.refetch });
  vi.stubGlobal("window", {
    location: { search: "sport=ride&lng=-85&lat=45&zoom=10" },
  });
});
afterEach(() => vi.unstubAllGlobals());
test("saved heatmap metadata refreshes on focus without timer polling", () => {
  useHeatmapFilters();
  expect(mocks.query.mock.calls[0][3]).toMatchObject({
    staleTime: 0,
    refetchOnWindowFocus: true,
  });
  expect(mocks.query.mock.calls[0][3].refetchInterval).toBeUndefined();
});
test.each([false, true])(
  "manual refresh flashes only successful reads: failed=%s",
  async (isError) => {
    mocks.refetch.mockResolvedValue({ isError });
    await useHeatmapFilters().refresh();
    expect(mocks.refetch).toHaveBeenCalledOnce();
    expect(toast.success).toHaveBeenCalledTimes(isError ? 0 : 1);
  },
);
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
