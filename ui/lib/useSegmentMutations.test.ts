import toast from "react-hot-toast";
import { beforeEach, expect, test, vi } from "vitest";
import { useSegmentMutations } from "./useSegmentMutations";
const mocks = vi.hoisted(() => ({
  invalidate: vi.fn().mockResolvedValue(undefined),
  analyses: vi.fn().mockResolvedValue(undefined),
  mutate: vi.fn().mockResolvedValue({ id: "segment" }),
}));
vi.mock("@tanstack/react-query", () => ({
  useQueryClient: () => ({ invalidateQueries: mocks.invalidate }),
}));
vi.mock("./useInvalidateActivityAnalyses", () => ({
  useInvalidateActivityAnalyses: () => mocks.analyses,
}));
vi.mock("./useApi", () => ({
  useApi: () => ({
    useMutation: () => ({ mutateAsync: mocks.mutate }),
    queryOptions: (method: string, route: string, options?: unknown) => ({
      queryKey: [method, route, options],
    }),
  }),
}));

beforeEach(() => vi.clearAllMocks());

test("segment edits refresh the list, current detail and affected activity reads", async () => {
  await useSegmentMutations("segment").save({ title: "Renamed" });
  expect(
    mocks.invalidate.mock.calls.map(([filters]) => filters.queryKey),
  ).toEqual([
    ["get", "/segments", undefined],
    ...[
      "/segments/{id}",
      "/segments/{id}/route",
      "/segments/{id}/efforts",
      "/segments/{id}/yearly-bests",
      "/segments/{id}/progress",
      "/segments/{id}/splits",
      "/segments/{id}/comparison",
    ].map((route) => ["get", route, { params: { path: { id: "segment" } } }]),
  ]);
  expect(mocks.analyses).toHaveBeenCalledOnce();
  expect(toast.success).toHaveBeenCalledOnce();
  expect(mocks.mutate).toHaveBeenCalledWith({
    params: { path: { id: "segment" } },
    body: { title: "Renamed" },
  });
});

test("explicit rebuild uses the existing segment and refreshes saved result queries", async () => {
  await useSegmentMutations("segment").rebuildSegment();
  expect(mocks.mutate).toHaveBeenCalledWith({
    params: { path: { id: "segment" } },
  });
  expect(mocks.invalidate).toHaveBeenCalledTimes(8);
  expect(mocks.analyses).toHaveBeenCalledOnce();
  expect(toast.success).toHaveBeenCalledOnce();
});

vi.mock("react-hot-toast", () => ({ default: { success: vi.fn() } }));
