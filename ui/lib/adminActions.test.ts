import toast from "react-hot-toast";
import { beforeEach, expect, test, vi } from "vitest";
import {
  useAdminActivityActions,
  type ActivityAction,
} from "./useAdminActivityActions";
import { useAdminDisconnect } from "./useAdminDisconnect";

const mocks = vi.hoisted(() => ({ mutate: vi.fn(), invalidate: vi.fn() }));
vi.mock("./useApi", () => ({
  useApi: () => ({ useMutation: () => ({ mutateAsync: mocks.mutate }) }),
}));
vi.mock("./useInvalidateAdmin", () => ({
  useInvalidateAdmin: () => mocks.invalidate,
}));
vi.mock("react-hot-toast", () => ({ default: { success: vi.fn() } }));
beforeEach(() => {
  vi.clearAllMocks();
  mocks.mutate.mockResolvedValue(undefined);
});

test.each<ActivityAction>(["reprocess", "rebuild", "delete"])(
  "admin %s sends the selected activity and reports queued work",
  async (action) => {
    await useAdminActivityActions("activity")(action);
    expect(mocks.mutate).toHaveBeenCalledWith({
      params: { path: { id: "activity" } },
    });
    expect(mocks.invalidate).toHaveBeenCalledOnce();
    expect(toast.success).toHaveBeenCalledWith(
      action === "delete"
        ? "Activity deletion queued."
        : "Activity processing queued.",
    );
  },
);

test("admin disconnect sends the selected user identity and refreshes saved lists", async () => {
  await useAdminDisconnect("owner")();
  expect(mocks.mutate).toHaveBeenCalledWith({
    params: { path: { id: "owner" } },
  });
  expect(mocks.invalidate).toHaveBeenCalledOnce();
  expect(toast.success).toHaveBeenCalledWith("Strava disconnected.");
});

test("failed admin actions do not report success", async () => {
  mocks.mutate.mockRejectedValueOnce(new Error("Unavailable"));
  await expect(useAdminDisconnect("owner")()).rejects.toThrow("Unavailable");
  expect(mocks.invalidate).not.toHaveBeenCalled();
  expect(toast.success).not.toHaveBeenCalled();
});
