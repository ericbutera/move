import toast from "react-hot-toast";
import { expect, test, vi } from "vitest";
import { useSaveHeartRateProfile } from "./useHeartRateProfiles";
const mocks = vi.hoisted(() => ({
  mutation: vi.fn(),
  invalidate: vi.fn(),
  saved: vi.fn(),
}));
vi.mock("./useApi", () => ({
  useApi: () => ({
    useMutation: mocks.mutation,
    queryOptions: () => ({ queryKey: ["zones"] }),
  }),
}));
vi.mock("@tanstack/react-query", () => ({
  useQueryClient: () => ({ invalidateQueries: mocks.invalidate }),
}));
vi.mock("react-hot-toast", () => ({ default: { success: vi.fn() } }));
test("saving a dated zone profile selects it, refreshes history and flashes success", async () => {
  useSaveHeartRateProfile(mocks.saved);
  const profile = {
    effective_date: "2024-05-01",
    ceilings_bpm: [130, 143, 151, 159],
  };
  await mocks.mutation.mock.calls[0][2].onSuccess(profile);
  expect(mocks.saved).toHaveBeenCalledWith(profile);
  expect(mocks.invalidate).toHaveBeenCalledOnce();
  expect(toast.success).toHaveBeenCalledOnce();
});
