import { afterEach, expect, test, vi } from "vitest";
import { currentMapLocation } from "./mapLocation";
afterEach(() => vi.unstubAllGlobals());
test("location resolves longitude then latitude through the browser API", async () => {
  const getCurrentPosition = vi.fn((success: PositionCallback) =>
    success({
      coords: { longitude: -85, latitude: 45 },
    } as GeolocationPosition),
  );
  vi.stubGlobal("navigator", { geolocation: { getCurrentPosition } });
  await expect(
    currentMapLocation(new AbortController().signal),
  ).resolves.toEqual([-85, 45]);
  expect(getCurrentPosition).toHaveBeenCalledOnce();
});
