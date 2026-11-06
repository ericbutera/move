import toast from "react-hot-toast";
import { expect, test, vi } from "vitest";
import { useUnitPreferenceMutation } from "./useUnitPreferenceMutation";
import { AUTH_IDENTITY_PATH } from "./authRoutes";

const fixture = vi.hoisted(() => ({ invalidate: vi.fn(), mutation: vi.fn() }));
vi.mock("@tanstack/react-query", () => ({
  useQueryClient: () => ({ invalidateQueries: fixture.invalidate }),
}));
vi.mock("./useApi", () => ({
  useApi: () => ({
    useMutation: fixture.mutation,
    queryOptions: (method: string, path: string) => ({
      queryKey: [method, path],
    }),
  }),
}));

test("saving units refreshes the current identity instead of caching a possibly signed-out profile", async () => {
  useUnitPreferenceMutation();
  const [method, path, options] = fixture.mutation.mock.calls[0]!;
  expect([method, path]).toEqual(["patch", "/account/preferences"]);
  const profile = { pid: "owner", unit_system: "metric" };
  await options.onSuccess(profile);
  expect(toast.success).toHaveBeenCalledWith("Display units saved.");
  expect(fixture.invalidate.mock.calls).toEqual([
    [{ queryKey: ["post", AUTH_IDENTITY_PATH] }],
    [{ queryKey: ["get", "/auth/current"] }],
  ]);
});

vi.mock("react-hot-toast", () => ({ default: { success: vi.fn() } }));
