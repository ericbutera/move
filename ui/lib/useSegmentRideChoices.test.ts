import { beforeEach, afterEach, expect, test, vi } from "vitest";
import { effortAttempt } from "@/tests/fixtures/effort";
import { useSegmentRideChoices } from "./useSegmentRideChoices";
const mocks = vi.hoisted(() => ({
  query: vi.fn(),
  replace: vi.fn(),
  params: new URLSearchParams(),
}));
vi.mock("react", () => ({ useEffect: (effect: () => void) => effect() }));
vi.mock("next/navigation", () => ({
  useSearchParams: () => mocks.params,
  useRouter: () => ({ replace: mocks.replace }),
  usePathname: () => "/segments/analysis",
}));
vi.mock("./useApi", () => ({
  useApi: () => ({ useInfiniteQuery: mocks.query }),
}));
beforeEach(() => {
  vi.clearAllMocks();
  vi.useFakeTimers();
  vi.setSystemTime(new Date(2026, 10, 8));
  mocks.params = new URLSearchParams(
    "segment_id=segment&year=2024&efforts=first",
  );
  mocks.query.mockReturnValue({
    data: {
      pages: [
        { efforts: [effortAttempt("first")] },
        { efforts: [effortAttempt("second")] },
      ],
    },
  });
});
afterEach(() => vi.useRealTimers());
test("ride choices combine every page within the selected calendar year", () => {
  const state = useSegmentRideChoices("segment");
  expect(state.efforts).toHaveLength(2);
  expect(state.value).toBe("first");
  const init = mocks.query.mock.calls[0][2],
    options = mocks.query.mock.calls[0][3];
  expect(init.params.query).toEqual({
    sort: "recent",
    from: new Date(2024, 0, 1).toISOString(),
    to: new Date(2025, 0, 1).toISOString(),
  });
  expect(options.pageParamName).toBe("page");
  expect(options.getNextPageParam({ page: 1, per_page: 25, total: 26 })).toBe(
    2,
  );
  expect(
    options.getNextPageParam({ page: 2, per_page: 25, total: 26 }),
  ).toBeUndefined();
});
test("filtering and clearing preserve the selected effort and use one URL update", () => {
  const state = useSegmentRideChoices("segment");
  state.filter("");
  expect(mocks.replace).toHaveBeenLastCalledWith(
    "/segments/analysis?segment_id=segment&efforts=first",
    { scroll: false },
  );
  state.select("second");
  expect(mocks.replace).toHaveBeenLastCalledWith(
    "/segments/analysis?segment_id=segment&year=2024&efforts=second",
    { scroll: false },
  );
});
test("invalid years fall back to unfiltered ride choices", () => {
  mocks.params.set("year", "invalid");
  expect(useSegmentRideChoices("segment").year).toBe("");
  expect(mocks.query.mock.calls[0][2].params.query).toEqual({ sort: "recent" });
});
test("does not request rides before a segment has been selected", () => {
  useSegmentRideChoices("");
  expect(mocks.query.mock.calls[0][3].enabled).toBe(false);
});
