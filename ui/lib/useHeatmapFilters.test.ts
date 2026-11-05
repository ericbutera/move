import { beforeEach, expect, test, vi } from "vitest";
import { useHeatmapFilters } from "./useHeatmapFilters";
const mocks = vi.hoisted(() => ({ query: vi.fn(), replace: vi.fn() }));
vi.mock("./useApi", () => ({ useApi: () => ({ useQuery: mocks.query }) }));
vi.mock("next/navigation", () => ({
  usePathname: () => "/maps",
  useSearchParams: () =>
    new URLSearchParams("sport=ride&lng=-85&lat=45&zoom=10"),
  useRouter: () => ({ replace: mocks.replace }),
}));
beforeEach(() => vi.clearAllMocks());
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
