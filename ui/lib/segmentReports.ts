export const SEGMENT_REPORTS = {
  analysis: {
    path: "/segments/analysis",
    title: "Segment Analysis",
    help: "Choose one of your segments with recorded efforts to compare distance-normalized splits and your theoretical best.",
  },
  progress: {
    path: "/segments/progress",
    title: "Segment Progress",
    help: "All time shows yearly bests. Year shows monthly bests. 6 months shows weekly bests. Month, Week and Day show each timed effort as an individual dot. The best-per-period views use trend lines. Filled backgrounds follow daily bests in effort views and saved winners in best-per-period views. Green indicates stronger performance; red indicates weaker performance. Hover a dot for its percentile against all your timed efforts on this segment; higher is faster. Use the arrows to browse earlier or later periods. Calendar boundaries use UTC.",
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

export function segmentReportSelectionHref(
  kind: SegmentReportKind,
  id: string,
  current: Pick<URLSearchParams, "get">,
) {
  const base = segmentReportHref(kind, id);
  if (kind !== "progress") return base;
  const extra = new URLSearchParams();
  for (const key of ["range", "date"]) {
    const value = current.get(key);
    if (value) extra.set(key, value);
  }
  const query = extra.toString();
  return base + (query ? "&" + query : "");
}
