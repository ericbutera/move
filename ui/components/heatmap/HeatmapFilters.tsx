"use client";
import ActivitySportFilter from "../activities/ActivitySportFilter";
import DateRangeFields from "../ui/DateRangeFields";
import type { useHeatmapFilters } from "@/lib/useHeatmapFilters";
export default function HeatmapFilters({
  state,
}: {
  state: ReturnType<typeof useHeatmapFilters>;
}) {
  return (
    <div className="flex flex-wrap items-end gap-3">
      <ActivitySportFilter
        value={state.filters.sport}
        onChange={(value) => state.set("sport", value)}
        allowAll
      />
      <DateRangeFields
        from={state.filters.from}
        to={state.filters.to}
        change={state.set}
      />
    </div>
  );
}
