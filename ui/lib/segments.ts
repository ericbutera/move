import type { components, paths } from "./openapi";

export type Segment =
  paths["/segments"]["get"]["responses"][200]["content"]["application/json"]["segments"][number];
export type SegmentPatch = components["schemas"]["SegmentPatch"];
export function alphabeticalSegments(segments: Segment[]) {
  return [...segments].sort((a, b) =>
    a.title.localeCompare(b.title, undefined, {
      sensitivity: "base",
      numeric: true,
    }),
  );
}
export const SEGMENT_FILE_ACCEPT = ".gpx,.tcx";
export const MAX_SEGMENT_BYTES = 5 * 1024 * 1024;

export function segmentFileError(file: File) {
  if (!/\.(gpx|tcx)$/i.test(file.name))
    return "Choose a GPX or TCX route file.";
  if (file.size === 0) return "The route file is empty.";
  if (file.size > MAX_SEGMENT_BYTES) return "Choose a route file up to 5 MiB.";
  return null;
}
