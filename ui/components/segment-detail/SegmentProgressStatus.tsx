import type { ProgressPage } from "@/lib/segmentProgress";
export default function SegmentProgressStatus({
  data,
}: {
  data?: ProgressPage;
}) {
  if (!data) return <p role="status">Loading progress…</p>;
  if (!data.calculated_at)
    return (
      <p role="status">
        Progress bests are awaiting calculation. Use the segment actions to
        rebuild its results.
      </p>
    );
  return <p>No dated, timed efforts are available in this period.</p>;
}
