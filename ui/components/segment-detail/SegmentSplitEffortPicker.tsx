"use client";
import { useSearchParams } from "next/navigation";
import { useSegmentEfforts } from "@/lib/useSegmentEfforts";
import type { SplitAnalysis } from "@/lib/segmentSplits";
import Pagination from "../ui/Pagination";
import SegmentSplitRideSelect from "./SegmentSplitRideSelect";
import QueryFeedback from "../ui/QueryFeedback";
export default function SegmentSplitEffortPicker({
  id,
  selected,
}: {
  id: string;
  selected?: SplitAnalysis["selected"];
}) {
  const { query, page, navigate } = useSegmentEfforts(id);
  const value =
    useSearchParams().get("efforts")?.split(",").filter(Boolean)[0] ?? "";
  const efforts = query.data?.efforts ?? [];
  return (
    <div className="space-y-2">
      <SegmentSplitRideSelect
        value={value}
        efforts={efforts}
        selectedTitle={selected?.title}
        change={(value) => navigate("efforts", value)}
      />
      <QueryFeedback
        query={query}
        pendingLabel="Loading efforts…"
        errorLabel="Efforts could not be loaded."
      />
      {query.data && (
        <Pagination
          page={page}
          perPage={25}
          total={query.data.total}
          onPageChange={(next) => navigate("page", String(next))}
        />
      )}
    </div>
  );
}
