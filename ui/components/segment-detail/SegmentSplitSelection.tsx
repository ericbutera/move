import Link from "next/link";
import { formatDateTime } from "@/lib/dateFormatting";
import type { SplitAnalysis } from "@/lib/segmentSplits";
export default function SegmentSplitSelection({
  data,
}: {
  data: SplitAnalysis;
}) {
  const selected = data.selected;
  return (
    <>
      {" "}
      {selected && (
        <p className="text-sm">
          <Link className="link" href={"/activities/" + selected.activity_id}>
            {selected.title}
          </Link>{" "}
          · {formatDateTime(selected.started_at)}
        </p>
      )}
      {data.selected_status === "pending" && (
        <p role="status">
          The selected effort&apos;s splits are awaiting calculation.
        </p>
      )}
      {data.selected_status === "unavailable" && (
        <p>
          The selected effort has no complete, continuous split data. Choose
          another effort above.
        </p>
      )}
    </>
  );
}
