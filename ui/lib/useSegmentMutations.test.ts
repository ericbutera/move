import { expect, test, vi } from "vitest";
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

test("segment edits refresh the list, current detail and affected activity reads", async () => {
  await useSegmentMutations("segment").save({ mode: "dh" });
  expect(
    mocks.invalidate.mock.calls.map(([filters]) => filters.queryKey),
  ).toEqual([
    ["get", "/segments", undefined],
    ["get", "/segments/{id}", { params: { path: { id: "segment" } } }],
  ]);
  expect(mocks.analyses).toHaveBeenCalledOnce();
  expect(mocks.mutate).toHaveBeenCalledWith({
    params: { path: { id: "segment" } },
    body: { mode: "dh" },
  });
});
