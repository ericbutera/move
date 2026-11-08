import type { SplitAnalysis } from "@/lib/segmentSplits";
export default function SegmentSplitSelection({
  data,
}: {
  data?: SplitAnalysis;
}) {
  if (!data) return <div role="status" aria-label="Loading split analysis" />;
  if (data.status === "pending")
    return <p role="status">Split results are awaiting calculation.</p>;
  if (data.status !== "ready")
    return (
      <p>
        No complete, continuous timed efforts are available for split analysis.
      </p>
    );
  if (data.selected_status === "pending")
    return (
      <p role="status">
        The selected effort&apos;s splits are awaiting calculation.
      </p>
    );
  return (
    <p>
      The selected effort has no complete, continuous split data. Choose another
      effort above.
    </p>
  );
}
