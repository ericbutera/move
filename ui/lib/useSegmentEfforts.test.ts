import { beforeEach, expect, test, vi } from "vitest";
import { useSegmentEfforts } from "./useSegmentEfforts";

const mocks = vi.hoisted(() => ({
  query: vi.fn(),
  replace: vi.fn(),
  params: new URLSearchParams(),
}));
vi.mock("next/navigation", () => ({
  useSearchParams: () => mocks.params,
  useRouter: () => ({ replace: mocks.replace }),
  usePathname: () => "/segments/segment",
}));
vi.mock("./useApi", () => ({
  useApi: () => ({ useQuery: mocks.query }),
}));

const existingRange = {
  from: "2024-09-01T00:00:00Z",
  to: "2024-10-01T00:00:00Z",
};

beforeEach(() => {
  vi.clearAllMocks();
  mocks.params = new URLSearchParams({
    sort: "fastest",
    page: "2",
    efforts: "first,second",
    ...existingRange,
  });
});

function changedParams() {
  const [href, options] = mocks.replace.mock.lastCall!;
  const url = new URL(href, "https://move.test");
  expect(url.pathname).toBe("/segments/segment");
  expect(options).toEqual({ scroll: false });
  return url.searchParams;
}

test("applying both date bounds together resets the page and filters the efforts request", () => {
  const range = {
    from: "2024-02-26T00:00:00.000Z",
    to: "2024-03-04T00:00:00.000Z",
  };
  useSegmentEfforts("segment").navigate(range);
  expect(mocks.replace).toHaveBeenCalledTimes(1);
  mocks.params = changedParams();
  expect(Object.fromEntries(mocks.params)).toEqual({
    sort: "fastest",
    efforts: "first,second",
    ...range,
  });
  expect(useSegmentEfforts("segment").dateRange).toEqual(range);
  expect(mocks.query).toHaveBeenLastCalledWith(
    "get",
    "/segments/{id}/efforts",
    {
      params: {
        path: { id: "segment" },
        query: { page: 1, sort: "fastest", ...range },
      },
    },
  );
});

test("editing one bound preserves the other and resets pagination", () => {
  useSegmentEfforts("segment").navigate({ from: "" });
  expect(Object.fromEntries(changedParams())).toEqual({
    sort: "fastest",
    efforts: "first,second",
    to: existingRange.to,
  });
});

test("pagination keeps the date range and selected efforts", () => {
  useSegmentEfforts("segment").navigate({ page: "3" });
  expect(Object.fromEntries(changedParams())).toEqual({
    sort: "fastest",
    page: "3",
    efforts: "first,second",
    ...existingRange,
  });
});

test("the all-time overall request excludes the saved personal date filters", () => {
  mocks.params.set("sort", "overall");
  expect(useSegmentEfforts("segment").dateRange).toEqual(existingRange);
  expect(mocks.query).toHaveBeenLastCalledWith(
    "get",
    "/segments/{id}/efforts",
    {
      params: {
        path: { id: "segment" },
        query: { page: 2, sort: "overall", from: undefined, to: undefined },
      },
    },
  );
});
