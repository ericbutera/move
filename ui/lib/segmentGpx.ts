import type { SegmentPoint } from "./segmentDetail";
import { downloadFile } from "./downloadFile";
const GPX_NAMESPACE = "http://www.topografix.com/GPX/1/1";
function xmlText(text: string) {
  return text
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;")
    .replaceAll("'", "&apos;");
}
function validPoint(point: SegmentPoint) {
  return (
    Number.isFinite(point.latitude) &&
    Math.abs(point.latitude) <= 90 &&
    Number.isFinite(point.longitude) &&
    Math.abs(point.longitude) <= 180 &&
    (point.elevation_m === null || Number.isFinite(point.elevation_m))
  );
}
// GPX uses XML decimals, which cannot contain JavaScript exponent notation.
function gpxNumber(value: number) {
  const text = String(value);
  if (!text.includes("e")) return text;
  const [coefficient, exponent] = text.split("e");
  const sign = value < 0 ? "-" : "",
    unsigned = coefficient.replace("-", "");
  const [integer, fraction = ""] = unsigned.split("."),
    digits = integer + fraction;
  const position = integer.length + Number(exponent);
  if (position <= 0) return sign + "0." + "0".repeat(-position) + digits;
  if (position >= digits.length)
    return sign + digits + "0".repeat(position - digits.length);
  return sign + digits.slice(0, position) + "." + digits.slice(position);
}
function trackPoint(point: SegmentPoint) {
  const elevation =
    point.elevation_m === null
      ? ""
      : "<ele>" + gpxNumber(point.elevation_m) + "</ele>";
  return (
    '<trkpt lat="' +
    gpxNumber(point.latitude) +
    '" lon="' +
    gpxNumber(point.longitude) +
    '">' +
    elevation +
    "</trkpt>"
  );
}
// Export the saved definition, preserving order, precision and absent elevations.
export function segmentGpx(title: string, points: SegmentPoint[]) {
  if (points.length < 2 || !points.every(validPoint))
    throw new Error("A complete segment route is required.");
  return (
    '<?xml version="1.0" encoding="UTF-8"?>\n' +
    '<gpx xmlns="' +
    GPX_NAMESPACE +
    '" version="1.1" creator="Move">' +
    "<trk><name>" +
    xmlText(title) +
    "</name><trkseg>" +
    points.map(trackPoint).join("") +
    "</trkseg></trk></gpx>"
  );
}
export function downloadSegmentGpx(
  segment: { id: string; title: string },
  points: SegmentPoint[],
) {
  const content = segmentGpx(segment.title, points);
  downloadFile(
    "segment-" + segment.id + ".gpx",
    new Blob([content], { type: "application/gpx+xml;charset=utf-8" }),
  );
}
