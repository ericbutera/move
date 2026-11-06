import toast from "react-hot-toast";
import { beforeEach, expect, test, vi } from "vitest";
import { useArchiveImport } from "./useArchiveImport";
const mocks = vi.hoisted(() => ({ query: vi.fn(), refetch: vi.fn() }));
vi.mock("next/navigation", () => ({ useRouter: () => ({ replace: vi.fn() }) }));
vi.mock("./useApi", () => ({
  useApi: () => ({
    useQuery: mocks.query,
    useMutation: () => ({ isPending: false, mutate: vi.fn() }),
  }),
}));
vi.mock("react-hot-toast", () => ({ default: { success: vi.fn() } }));
beforeEach(() => {
  vi.clearAllMocks();
  mocks.query.mockReturnValue({ refetch: mocks.refetch });
});
test.each([false, true])(
  "manual refresh flashes only successful reads: failed=%s",
  async (isError) => {
    mocks.refetch.mockResolvedValue({ isError });
    await useArchiveImport("archive").refresh();
    expect(mocks.refetch).toHaveBeenCalledOnce();
    expect(toast.success).toHaveBeenCalledTimes(isError ? 0 : 1);
    expect(mocks.query.mock.calls[0][3].refetchInterval).toBeUndefined();
  },
);
