import { expect, test, vi } from "vitest";
import { useUserReprocess } from "./useUserReprocess";
const mocks = vi.hoisted(() => ({
  query: vi.fn(),
  mutation: vi.fn(),
  mutate: vi.fn(),
  refetch: vi.fn(),
}));
vi.mock("./useApi", () => ({
  useApi: () => ({ useQuery: mocks.query, useMutation: mocks.mutation }),
}));
vi.mock("react-hot-toast", () => ({ default: { success: vi.fn() } }));
test("account reprocessing uses generated endpoints and explicit progress refresh", () => {
  mocks.query.mockReturnValue({ refetch: mocks.refetch });
  mocks.mutation.mockReturnValue({ mutate: mocks.mutate });
  const controller = useUserReprocess("target-user");
  controller.start();
  const params = { path: { user_id: "target-user" } };
  expect(mocks.query).toHaveBeenCalledWith(
    "get",
    "/admin/users/{user_id}/activities/reprocess",
    { params },
    expect.objectContaining({ refetchOnWindowFocus: true }),
  );
  expect(mocks.query.mock.calls[0][3].refetchInterval).toBeUndefined();
  expect(mocks.mutate).toHaveBeenCalledWith({ params });
  mocks.mutation.mock.calls[0][2].onSuccess();
  expect(mocks.refetch).toHaveBeenCalledOnce();
});
