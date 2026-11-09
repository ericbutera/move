import { afterEach, beforeEach, expect, test, vi } from "vitest";
import {
  progressPageFixture,
  progressPointFixture,
} from "@/tests/fixtures/progress";
import { useSegmentProgress } from "./useSegmentProgress";
const mocks = vi.hoisted(() => ({
  query: vi.fn(),
  replace: vi.fn(),
  next: vi.fn(),
  params: new URLSearchParams(),
}));
vi.mock("react", async (original) => ({
  ...(await original<typeof import("react")>()),
  useEffect: (effect: () => void) => effect(),
}));
vi.mock("next/navigation", () => ({
  useSearchParams: () => mocks.params,
  useRouter: () => ({ replace: mocks.replace }),
  usePathname: () => "/segments/progress",
}));
vi.mock("./useApi", () => ({
  useApi: () => ({ useInfiniteQuery: mocks.query }),
}));
beforeEach(() => {
  vi.clearAllMocks();
  vi.useFakeTimers();
  vi.setSystemTime(new Date("2026-11-09T12:00:00Z"));
  mocks.params = new URLSearchParams(
    "segment_id=segment&range=month&date=2026-11-08&page=2",
  );
  const points = Array.from({ length: 30 }, (_, index) => ({
    ...progressPointFixture,
    effort_id: String(index),
  }));
  mocks.query.mockReturnValue({
    data: {
      pages: [
        { ...progressPageFixture, total: 30, points: points.slice(0, 25) },
        {
          ...progressPageFixture,
          total: 30,
          page: 2,
          points: points.slice(25),
        },
      ],
    },
    hasNextPage: false,
    isFetching: false,
    isError: false,
    fetchNextPage: mocks.next,
  });
});
afterEach(() => vi.useRealTimers());
test("loads bounded pages for the complete chart while the table keeps shared numbered pages", () => {
  const state = useSegmentProgress("segment");
  expect(state.points).toHaveLength(30);
  expect(state.visible.map((point) => point.effort_id)).toEqual([
    "25",
    "26",
    "27",
    "28",
    "29",
  ]);
  expect(mocks.query.mock.calls[0][2].params.query).toEqual({
    range: "month",
    date: "2026-11-08",
  });
  const options = mocks.query.mock.calls[0][3];
  expect(options.getNextPageParam({ page: 1, per_page: 25, total: 30 })).toBe(
    2,
  );
  expect(
    options.getNextPageParam({ page: 2, per_page: 25, total: 30 }),
  ).toBeUndefined();
});
test("range/date navigation retains the segment, resets table paging and avoids scrolling", () => {
  const state = useSegmentProgress("segment");
  state.navigate("range", "week");
  expect(mocks.replace).toHaveBeenCalledWith(
    "/segments/progress?segment_id=segment&range=week&date=2026-11-09",
    { scroll: false },
  );
  state.navigate("date", "2026-10-01");
  expect(mocks.replace).toHaveBeenLastCalledWith(
    "/segments/progress?segment_id=segment&range=month&date=2026-10-01",
    { scroll: false },
  );
  useSegmentProgress("");
  expect(mocks.query.mock.calls[1][3].enabled).toBe(false);
});
test.each(["all", "year", "six_months", "month", "week", "day"])(
  "the %s quick filter returns to the current period even when reselected after browsing history",
  (range) => {
    mocks.params.set("range", range);
    mocks.params.set("date", "2024-02-10");
    const state = useSegmentProgress("segment");
    state.navigate("range", range);
    expect(mocks.replace).toHaveBeenCalledWith(
      `/segments/progress?segment_id=segment&range=${range}&date=2026-11-09`,
      { scroll: false },
    );
  },
);
test("table pagination retains the browsed period", () => {
  const state = useSegmentProgress("segment");
  state.navigate("page", "1");
  expect(mocks.replace).toHaveBeenCalledWith(
    "/segments/progress?segment_id=segment&range=month&date=2026-11-08&page=1",
    { scroll: false },
  );
});
