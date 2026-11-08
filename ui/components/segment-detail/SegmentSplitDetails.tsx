import type { SplitAnalysis, SplitControls } from "@/lib/segmentSplits";
import AppCard from "../ui/AppCard";
import SegmentSplitChart from "./SegmentSplitChart";
import SegmentSplitTable from "./SegmentSplitTable";
import SegmentSplitSelection from "./SegmentSplitSelection";
export default function SegmentSplitDetails({
  data,
  count,
  controls,
}: {
  data?: SplitAnalysis;
  count: number;
  controls: SplitControls;
}) {
  const ready = data?.status === "ready";
  return (
    <>
      <AppCard bodyClassName="gap-0">
        <div className="h-72">
          {ready && data.selected_status === "ready" ? (
            <SegmentSplitChart sections={data.sections} controls={controls} />
          ) : (
            <div className="grid h-full place-items-center">
              <SegmentSplitSelection data={data} />
            </div>
          )}
        </div>
      </AppCard>
      <AppCard bodyClassName="gap-0">
        <div className="h-[28rem] overflow-auto">
          <SegmentSplitTable
            sections={ready ? data.sections : []}
            count={count}
            controls={controls}
          />
        </div>
      </AppCard>
      <p className="text-sm text-base-content/60">
        Based on {data?.effort_count ?? "—"} continuous timed efforts. Choose a
        ride above or use the fastest complete effort.
      </p>
    </>
  );
}
