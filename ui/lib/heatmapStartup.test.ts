import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { deferred } from "@/tests/deferred";
import { heatmapViewFixture as fixture } from "@/tests/fixtures/heatmapView";
import { currentMapLocation } from "./mapLocation";
vi.mock("./mapLocation", () => ({ currentMapLocation: vi.fn() }));
vi.mock("./mapRegions", () => ({ locateMapRegion: vi.fn() }));
beforeEach(() => vi.resetAllMocks());
afterEach(() => vi.unstubAllGlobals());
test("automatic startup uses browser location at the local zoom", async () => {
  const { map, view } = fixture();
  vi.mocked(currentMapLocation).mockResolvedValue([-85, 45]);
  view.locateInitially();
  await vi.waitFor(() =>
    expect(map.jumpTo).toHaveBeenCalledWith({ center: [-85, 45], zoom: 13 }),
  );
});
test("denied automatic location keeps the riding fallback without an error", async () => {
  const { map, error, view } = fixture();
  vi.mocked(currentMapLocation).mockRejectedValue(new Error("denied"));
  view.locateInitially();
  await vi.waitFor(() => expect(currentMapLocation).toHaveBeenCalledOnce());
  expect(map.jumpTo).not.toHaveBeenCalled();
  expect(error).not.toHaveBeenCalledWith(true);
});
test.each(["gesture", "preset"])(
  "a %s supersedes a late automatic location",
  async (action) => {
    const { map, view } = fixture();
    const pending = deferred<[number, number]>();
    vi.mocked(currentMapLocation).mockReturnValue(pending.promise);
    view.locateInitially();
    if (action === "gesture")
      map.on.mock.calls[0][1]({ originalEvent: new Event("pointerdown") });
    else view.request("full");
    pending.resolve([-85, 45]);
    await pending.promise;
    expect(map.jumpTo).not.toHaveBeenCalled();
  },
);
