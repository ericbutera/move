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
test.each([false, true])(
  "saved crop resets replaced effort selections: editing=%s",
  async (editing) => {
    const source = builderFixture();
    if (editing)
      source.edit = {
        id: "segment",
        sha256: "b".repeat(64),
        title: "Hill",
        first_sample: 0,
        last_sample: 6,
      };
    await useSaveSegmentCrop(source).save(
      builderCrop(source, "Hill", { start: 0, end: 2 }),
    );
    expect(mocks.push).toHaveBeenCalledWith(
      "/segments/segment" + (editing ? "?efforts=" : ""),
    );
    expect(mocks.invalidate).toHaveBeenCalledOnce();
    expect(toast.success).toHaveBeenCalledWith("Segment saved.");
  },
);

vi.mock("react-hot-toast", () => ({ default: { success: vi.fn() } }));
