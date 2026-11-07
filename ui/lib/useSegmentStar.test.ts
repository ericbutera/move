import { beforeEach, expect, test, vi } from "vitest";
import toast from "react-hot-toast";
import { useSegmentStar } from "./useSegmentStar";

const mocks = vi.hoisted(() => ({ mutate: vi.fn(), invalidate: vi.fn() }));
vi.mock("./useApi", () => ({
  useApi: () => ({
    useMutation: () => ({ mutateAsync: mocks.mutate, isPending: false }),
  }),
}));
vi.mock("./useInvalidateSegment", () => ({
  useInvalidateSegment: () => mocks.invalidate,
}));
vi.mock("react-hot-toast", () => ({ default: { success: vi.fn() } }));
beforeEach(() => {
  vi.clearAllMocks();
  mocks.mutate.mockResolvedValue(undefined);
});

test.each([true, false])(
  "starred=%s saves a rider preference and refreshes all segment surfaces",
  async (starred) => {
    await useSegmentStar("segment").save(starred);
    expect(mocks.mutate).toHaveBeenCalledWith({
      params: { path: { id: "segment" } },
      body: { starred },
    });
    expect(mocks.invalidate).toHaveBeenCalledOnce();
    expect(toast.success).toHaveBeenCalledWith(
      starred ? "Segment starred." : "Segment unstarred.",
    );
  },
);
