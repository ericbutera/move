import { beforeEach, expect, test, vi } from "vitest";
import { segmentFixture } from "@/tests/fixtures/segment";
import { useSegmentChoices } from "./useSegmentChoices";
const mocks = vi.hoisted(() => ({
  query: vi.fn(),
  fetch: vi.fn(),
  hasNextPage: false,
  isFetching: false,
  isError: false,
}));
vi.mock("react", () => ({ useEffect: (effect: () => void) => effect() }));
vi.mock("./useApi", () => ({
  useApi: () => ({ useInfiniteQuery: mocks.query }),
}));
beforeEach(() => {
  vi.clearAllMocks();
  mocks.hasNextPage = false;
  mocks.isFetching = false;
  mocks.isError = false;
  mocks.query.mockImplementation(() => ({
    ...mocks,
    fetchNextPage: mocks.fetch,
    data: {
      pages: [
        { segments: [{ ...segmentFixture, title: "Zulu" }] },
        { segments: [{ ...segmentFixture, title: "alpha" }] },
      ],
    },
  }));
});
test("all segment pages feed one alphabetical selector", () => {
  expect(useSegmentChoices().segments.map((segment) => segment.title)).toEqual([
    "alpha",
    "Zulu",
  ]);
  const [method, route, init, options] = mocks.query.mock.calls[0];
  expect([method, route, init]).toEqual([
    "get",
    "/segments",
    { params: { query: { limit: 100 } } },
  ]);
  expect(options.getNextPageParam({ next_cursor: "next" })).toBe("next");
  expect(options.getNextPageParam({ next_cursor: null })).toBeUndefined();
});
test("loads remaining pages automatically without concurrent requests or error loops", () => {
  mocks.hasNextPage = true;
  useSegmentChoices();
  expect(mocks.fetch).toHaveBeenCalledOnce();
  mocks.fetch.mockClear();
  mocks.isFetching = true;
  useSegmentChoices();
  expect(mocks.fetch).not.toHaveBeenCalled();
  mocks.isFetching = false;
  mocks.isError = true;
  useSegmentChoices();
  expect(mocks.fetch).not.toHaveBeenCalled();
});
