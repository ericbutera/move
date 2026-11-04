import type { Attempt } from "@/lib/segmentDetail";
import SegmentComparisonChart from "./SegmentComparisonChart";
import RacePlaybackWorkspace from "./RacePlaybackWorkspace";
export default function SegmentComparisonWorkspace({
  efforts,
}: {
  efforts: Attempt[];
}) {
  return (
    <div className="space-y-5">
      <SegmentComparisonChart efforts={efforts} />
      <RacePlaybackWorkspace efforts={efforts} />
    </div>
  );
}
