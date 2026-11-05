export const SEGMENT_REPORTS = {
  analysis: { path: "/segments/analysis", title: "Segment Analysis" },
  progress: { path: "/segments/progress", title: "Segment Progress" },
} as const;
export type SegmentReportKind = keyof typeof SEGMENT_REPORTS;
export function segmentReportHref(
  kind: SegmentReportKind,
  id: string,
  efforts?: string | null,
) {
  const params = new URLSearchParams({ segment_id: id });
  if (kind === "analysis" && efforts) params.set("efforts", efforts);
  return SEGMENT_REPORTS[kind].path + "?" + params;
}
