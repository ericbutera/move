import SegmentSplitSelection from "./SegmentSplitSelection";
import { splitSeconds, type SplitAnalysis } from "@/lib/segmentSplits";
export default function SegmentSplitSummary({ data }: { data: SplitAnalysis }) {
  const selected = data.selected;
  const values = [
    { label: "Selected ride", value: splitSeconds(selected?.duration_seconds) },
    {
      label: "Theoretical best",
      value: splitSeconds(data.theoretical_seconds),
    },
    {
      label: "Time available",
      value:
        data.selected_status === "ready"
          ? splitSeconds(selected?.available_seconds)
          : "--",
    },
  ];
  return (
    <>
      <div className="grid gap-3 sm:grid-cols-3">
        {values.map(({ label, value }) => (
          <div
            key={label}
            className="rounded-box border border-base-300 bg-base-200/60 p-3"
          >
            <div className="text-xs text-base-content/60">{label}</div>
            <div className="mt-1 text-lg font-semibold">{value}</div>
          </div>
        ))}
      </div>
      <SegmentSplitSelection data={data} />
    </>
  );
}
