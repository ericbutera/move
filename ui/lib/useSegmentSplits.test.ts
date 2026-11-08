import { beforeEach, expect, test, vi } from "vitest";
import { keepPreviousData } from "@tanstack/react-query";
import { useSegmentSplits } from "./useSegmentSplits";
const mocks = vi.hoisted(() => ({
  query: vi.fn(),
  params: new URLSearchParams(),
}));
vi.mock("react", async (original) => ({
  ...(await original<typeof import("react")>()),
  useState: (initial: unknown) => [initial, vi.fn()],
}));
vi.mock("next/navigation", () => ({ useSearchParams: () => mocks.params }));
vi.mock("./useApi", () => ({ useApi: () => ({ useQuery: mocks.query }) }));
beforeEach(() => {
  vi.clearAllMocks();
  mocks.params = new URLSearchParams("efforts=ride,other");
});
test("starts with five splits and retains completed results while a new selection loads", () => {
  expect(useSegmentSplits("segment").count).toBe(5);
  expect(mocks.query.mock.calls[0]).toEqual([
    "get",
    "/segments/{id}/splits",
    {
      params: {
        path: { id: "segment" },
        query: { split_count: 5, effort_id: "ride" },
      },
    },
    { enabled: true, placeholderData: keepPreviousData },
  ]);
  expect(keepPreviousData({ sections: [1] })).toEqual({ sections: [1] });
});
test("does not request a blank segment while its choices load", () => {
  useSegmentSplits("");
  for (const call of mocks.query.mock.calls)
    expect(call[3].enabled).toBe(false);
});
