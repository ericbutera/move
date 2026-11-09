import { expect, test, vi } from "vitest";
import { useSegmentRegeneration } from "./useSegmentRegeneration";

const mocks = vi.hoisted(() => ({ mutate: vi.fn(), mutation: vi.fn() }));
vi.mock("./useApi", () => ({
  useApi: () => ({ useMutation: mocks.mutation }),
}));

test("regeneration queues one durable task with the exact selected saved IDs", () => {
  mocks.mutation.mockReturnValue({ mutate: mocks.mutate });
  useSegmentRegeneration("owner").queue(["segment-1", "segment-2"]);
  expect(mocks.mutation).toHaveBeenCalledWith(
    "post",
    "/admin/users/{id}/segments/regenerate",
  );
  expect(mocks.mutate).toHaveBeenCalledOnce();
  expect(mocks.mutate).toHaveBeenCalledWith({
    params: { path: { id: "owner" } },
    body: { ids: ["segment-1", "segment-2"] },
  });
});
