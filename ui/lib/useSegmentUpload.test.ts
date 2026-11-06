import toast from "react-hot-toast";
import { expect, test, vi } from "vitest";
import { useSegmentUpload } from "./useSegmentUpload";
const mocks = vi.hoisted(() => ({
  state: vi.fn(),
  mutate: vi.fn(),
  invalidate: vi.fn(),
  uploaded: vi.fn(),
}));
vi.mock("react", () => ({ useState: mocks.state }));
vi.mock("react-hot-toast", () => ({ default: { success: vi.fn() } }));
vi.mock("./useApi", () => ({
  useApi: () => ({ useMutation: () => ({ mutateAsync: mocks.mutate }) }),
}));
vi.mock("./useInvalidateSegment", () => ({
  useInvalidateSegment: () => mocks.invalidate,
}));
test("segment upload flashes the saved title and refreshes the list", async () => {
  const file = new File(["<gpx/>"], "segment.gpx", {
    type: "application/gpx+xml",
  });
  mocks.state
    .mockReturnValueOnce([0, vi.fn()])
    .mockReturnValueOnce([file, vi.fn()]);
  mocks.mutate.mockResolvedValue({ title: "Hill" });
  await useSegmentUpload(mocks.uploaded).upload();
  expect(mocks.uploaded).toHaveBeenCalledOnce();
  expect(mocks.invalidate).toHaveBeenCalledOnce();
  expect(toast.success).toHaveBeenCalledWith("Saved Hill.");
});
