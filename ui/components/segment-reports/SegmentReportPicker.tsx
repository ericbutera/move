"use client";
import type { useSegmentReport } from "@/lib/useSegmentReport";
import SegmentFilters from "../segments/SegmentFilters";
import SegmentListNotice from "../segments/SegmentListNotice";
import Pagination from "../ui/Pagination";
import SegmentReportSelect from "./SegmentReportSelect";
export default function SegmentReportPicker({
  state,
}: {
  state: ReturnType<typeof useSegmentReport>;
}) {
  const { list } = state;
  const segments = list.query.data?.segments ?? [];
  return (
    <div className="space-y-3">
      <SegmentFilters
        search={list.search}
        mode={list.mode}
        filter={list.filter}
      />
      <SegmentListNotice
        pending={list.query.isPending}
        error={list.query.isError}
        empty={segments.length === 0}
        filtered={!!list.search || !!list.mode}
        onRetry={() => void list.query.refetch()}
      />
      <SegmentReportSelect state={state} />
      <Pagination {...list.pagination} />
    </div>
  );
}
