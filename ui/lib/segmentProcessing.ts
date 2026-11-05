import type { Segment } from "./segments";
export const SEGMENT_STATUS_REFRESH_MS = 5_000;

export function segmentProcessingMessage(segment: Segment) {
  switch (segment.processing_status) {
    case "pending":
      return "Matching activity history…";
    case "failed":
      return "Matching failed. Use Rebuild results to try again.";
    case "cancelled":
      return "Matching was cancelled. Use Rebuild results to try again.";
    case "ready":
      return null;
  }
}

export function segmentResultsChanged(
  previous: Segment | undefined,
  current: Segment | undefined,
) {
  return (
    !!previous &&
    !!current &&
    previous.id === current.id &&
    current.processing_status !== "pending" &&
    (previous.processing_status !== current.processing_status ||
      previous.statistics?.calculated_at !== current.statistics?.calculated_at)
  );
}
