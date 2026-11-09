import type { useSegmentProgress } from "@/lib/useSegmentProgress";
import { progressSummary } from "@/lib/segmentProgress";
import Pagination from "../ui/Pagination";
import SegmentProgressChartFrame from "./SegmentProgressChartFrame";
import SegmentProgressTable from "./SegmentProgressTable";
export default function SegmentProgressResults({
  state,
  id,
}: {
  state: ReturnType<typeof useSegmentProgress>;
  id: string;
}) {
  return (
    <>
      <SegmentProgressChartFrame data={state.data} points={state.points} />
      <p className="min-h-6 text-sm text-base-content/70">
        {progressSummary(state.data, state.points)}
      </p>
      <div className="h-[28rem] w-full min-w-0 overflow-auto">
        <SegmentProgressTable
          points={state.visible}
          id={id}
          grain={state.data?.grain ?? "year"}
        />
      </div>
      <div className="min-h-12">
        <Pagination
          page={state.page}
          perPage={25}
          total={state.data?.total ?? 0}
          disabled={state.query.isFetching}
          onPageChange={(page) => state.navigate("page", String(page))}
        />
      </div>
    </>
  );
}
