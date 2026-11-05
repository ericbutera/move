import { expect, test, vi } from "vitest";
import { segmentGpx, downloadSegmentGpx } from "./segmentGpx";
import { downloadFile } from "./downloadFile";
import type { SegmentPoint } from "./segmentDetail";
vi.mock("./downloadFile", () => ({ downloadFile: vi.fn() }));
function points(): SegmentPoint[] {
  return [
    {
      latitude: 44.123456789,
      longitude: -85.123456789,
      elevation_m: 0,
      distance_meters: 0,
    },
    {
      latitude: 44.124,
      longitude: -85.124,
      elevation_m: null,
      distance_meters: 100,
    },
    {
      latitude: 44.125,
      longitude: -85.125,
      elevation_m: 123.456,
      distance_meters: 200,
    },
  ];
}
test("GPX preserves ordered precision, zero and missing elevations without inventing sensors", () => {
  const xml = segmentGpx('Pine & Oak <north> "ride"', points());
  expect(xml).toContain("Pine &amp; Oak &lt;north&gt; &quot;ride&quot;");
  expect(xml).toContain(
    '<trkpt lat="44.123456789" lon="-85.123456789"><ele>0</ele></trkpt>',
  );
  expect(xml).toContain('<trkpt lat="44.124" lon="-85.124"></trkpt>');
  expect(xml).toContain("<ele>123.456</ele>");
  expect(xml.match(/<trkpt /g)).toHaveLength(3);
  expect(xml).not.toMatch(/<(time|hr|cad)>/);
  expect(segmentGpx('Pine & Oak <north> "ride"', points())).toBe(xml);
});
test("incomplete or invalid routes cannot produce partial downloads", () => {
  expect(() => segmentGpx("Hill", [])).toThrow();
  expect(() => segmentGpx("Hill", points().slice(0, 1))).toThrow();
  const invalid = points();
  invalid[1].latitude = NaN;
  expect(() => segmentGpx("Hill", invalid)).toThrow();
});
test("download uses GPX content and an ID-based filename", async () => {
  downloadSegmentGpx({ id: "123", title: "Test hill" }, points());
  const [filename, blob] = vi.mocked(downloadFile).mock.calls.at(-1)!;
  expect(filename).toBe("segment-123.gpx");
  expect(blob.type).toBe("application/gpx+xml;charset=utf-8");
  expect(await blob.text()).toBe(segmentGpx("Test hill", points()));
});

test("GPX decimal fields never use exponent notation", () => {
  const small = points();
  small[0] = {
    ...small[0],
    latitude: 1.234e-7,
    longitude: -1e-8,
    elevation_m: 1e21,
  };
  const xml = segmentGpx("Tiny coordinates", small);
  expect(xml).toContain('lat="0.0000001234" lon="-0.00000001"');
  expect(xml).toContain("<ele>1000000000000000000000</ele>");
});
