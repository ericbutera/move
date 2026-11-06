import toast from "react-hot-toast";
import { beforeEach, expect, test, vi } from "vitest";
import { builderFixture } from "@/tests/fixtures/segmentBuilder";
import { builderCrop } from "./segmentBuilder";
import { useSaveSegmentCrop } from "./useSaveSegmentCrop";
const mocks = vi.hoisted(() => ({
  push: vi.fn(),
  invalidate: vi.fn().mockResolvedValue(undefined),
  mutate: vi.fn().mockResolvedValue({ id: "segment" }),
}));
vi.mock("next/navigation", () => ({ useRouter: () => ({ push: mocks.push }) }));
vi.mock("./useInvalidateSegment", () => ({
  useInvalidateSegment: () => mocks.invalidate,
}));
vi.mock("./useApi", () => ({
  useApi: () => ({ useMutation: () => ({ mutateAsync: mocks.mutate }) }),
}));
beforeEach(() => vi.clearAllMocks());
test("saved crop creates a new immutable segment", async () => {
  const source = builderFixture();
  await useSaveSegmentCrop(source).save(
    builderCrop(source, "Hill", { start: 0, end: 2 }),
  );
  expect(mocks.push).toHaveBeenCalledWith("/segments/segment");
  expect(mocks.invalidate).toHaveBeenCalledOnce();
  expect(toast.success).toHaveBeenCalledWith("Segment saved.");
});

vi.mock("react-hot-toast", () => ({ default: { success: vi.fn() } }));
