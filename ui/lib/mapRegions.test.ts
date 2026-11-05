import { gzipSync } from "node:zlib";
import { afterEach, expect, test, vi } from "vitest";
import { islandRegions } from "@/tests/fixtures/mapRegions";
import { locateMapRegion } from "./mapRegions";
afterEach(() => vi.unstubAllGlobals());
test("bundled regions decompress once and are reused for later camera requests", async () => {
  const bytes = new Uint8Array(gzipSync(JSON.stringify(islandRegions)));
  const fetch = vi.fn().mockResolvedValue(new Response(bytes));
  vi.stubGlobal("fetch", fetch);
  const signal = new AbortController().signal;
  const expected = { name: "Islands", bounds: [0, 0, 12, 12] };
  await expect(locateMapRegion([11, 11], signal)).resolves.toEqual(expected);
  await expect(locateMapRegion([3, 3], signal)).resolves.toEqual(expected);
  expect(fetch).toHaveBeenCalledOnce();
});
