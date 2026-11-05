import type { Segment } from "@/lib/segments";
import { segmentProcessingMessage } from "@/lib/segmentProcessing";

export default function SegmentProcessingNotice({
  segment,
}: {
  segment: Segment;
}) {
  const message = segmentProcessingMessage(segment);
  if (!message) return null;
  const failed = segment.processing_status === "failed";
  return (
    <p
      role={failed ? "alert" : "status"}
      className={
        failed ? "mt-1 text-xs text-error" : "mt-1 text-xs text-base-content/60"
      }
    >
      {message} {segment.statistics && "Showing the last completed results."}
    </p>
  );
}
