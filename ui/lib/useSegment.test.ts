import { beforeEach, expect, test, vi } from "vitest";
import { segmentFixture } from "@/tests/fixtures/segment";
import type { Segment } from "./segments";
import { useSegment } from "./useSegment";
import { useSegmentPage } from "./useSegmentPage";
const mocks = vi.hoisted(() => ({
  data: undefined as Segment | undefined,
  previous: { current: undefined as Segment | undefined },
  invalidate: vi.fn(),
  query: vi.fn(),
}));
vi.mock("react", () => ({
  useRef: () => mocks.previous,
  useEffect: (effect: () => void) => effect(),
}));
vi.mock("./useApi", () => ({ useApi: () => ({ useQuery: mocks.query }) }));
vi.mock("./useInvalidateSegment", () => ({
  useInvalidateSegment: () => mocks.invalidate,
}));
beforeEach(() => {
  vi.clearAllMocks();
  mocks.previous.current = undefined;
  mocks.query.mockImplementation(() => ({ data: mocks.data }));
});
test("a completed rebuild refreshes dependents once", () => {
  mocks.data = { ...segmentFixture, processing_status: "pending" };
  useSegment("segment");
  mocks.data = segmentFixture;
  useSegment("segment");
  useSegment("segment");
  expect(mocks.invalidate).toHaveBeenCalledOnce();
});
test("the visible segment page refreshes without losing its filters or cursor", () => {
  useSegmentPage("hill", "dh", "next-page");
  expect(mocks.query.mock.calls[0].slice(0, 3)).toEqual([
    "get",
    "/segments",
    {
      params: {
        query: { limit: 25, cursor: "next-page", search: "hill", mode: "dh" },
      },
    },
  ]);
  expect(mocks.query.mock.calls[0][3].refetchInterval).toBeUndefined();
});
