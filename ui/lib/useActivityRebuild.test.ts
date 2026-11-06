import toast from "react-hot-toast";
import { beforeEach, expect, test, vi } from "vitest";
import { useActivityRebuild } from "./useActivityRebuild";
const mocks = vi.hoisted(() => ({ mutate: vi.fn() }));
vi.mock("./useApi", () => ({
  useApi: () => ({ useMutation: () => ({ mutateAsync: mocks.mutate }) }),
}));
vi.mock("react-hot-toast", () => ({ default: { success: vi.fn() } }));
beforeEach(() => vi.clearAllMocks());
test.each([false, true])(
  "accepted processing flashes the queued action: original=%s",
  async (original) => {
    await useActivityRebuild("ride").queue(original);
    expect(mocks.mutate).toHaveBeenCalledWith({
      params: { path: { id: "ride" } },
    });
    expect(toast.success).toHaveBeenCalledWith(
      original
        ? "Original reprocessing queued."
        : "Activity analysis rebuild queued.",
    );
  },
);
