import toast from "react-hot-toast";
import { beforeEach, expect, test, vi } from "vitest";
import { useActivityMutations } from "./useActivityMutations";
const mocks = vi.hoisted(() => ({ mutate: vi.fn(), invalidate: vi.fn() }));
vi.mock("./useApi", () => ({
  useApi: () => ({ useMutation: () => ({ mutateAsync: mocks.mutate }) }),
}));
vi.mock("./useInvalidateActivity", () => ({
  useInvalidateActivity: () => mocks.invalidate,
}));
vi.mock("react-hot-toast", () => ({ default: { success: vi.fn() } }));
beforeEach(() => vi.clearAllMocks());
test.each([false, true])(
  "saved activity action flashes success: deleting=%s",
  async (deleting) => {
    const actions = useActivityMutations("ride");
    if (deleting) await actions.deleteActivity();
    else await actions.save({ title: "Ride" });
    expect(mocks.invalidate).toHaveBeenCalledWith(deleting);
    expect(toast.success).toHaveBeenCalledWith(
      deleting ? "Activity deleted." : "Activity saved.",
    );
  },
);
