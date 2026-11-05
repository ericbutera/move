export const SEGMENT_REPORTS = {
  analysis: {
    path: "/segments/analysis",
    title: "Segment Analysis",
    help: "Choose one of your segments with recorded efforts to compare distance-normalized splits and your theoretical best.",
  },
  progress: {
    path: "/segments/progress",
    title: "Segment Progress",
    help: "Choose one of your segments with recorded efforts to see the fastest time from each year.",
  },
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
